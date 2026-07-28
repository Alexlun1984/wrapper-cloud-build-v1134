package config

import (
	"bufio"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestOpenAPIContractHasCurrentCatalogsLearningAndResolvedLocalRefs(t *testing.T) {
	payload, err := os.ReadFile("../../../docs/openapi-v0.2.yaml")
	if err != nil {
		t.Fatalf("read OpenAPI contract: %v", err)
	}

	contract := strings.ReplaceAll(string(payload), "\r\n", "\n")
	if !strings.Contains(contract, "\n  version: 1.5.0\n") {
		t.Fatal("OpenAPI contract must declare version 1.5.0")
	}

	for _, path := range []string{"/skills", "/skills/{skillId}", "/skill-kits", "/skill-kits/{kitId}", "/coefficients", "/coefficients/{coefficientId}", "/learning-materials", "/learning-materials/{materialId}", "/learning-courses", "/learning-courses/{courseId}", "/learning-lessons", "/learning-lessons/{lessonId}", "/employees/{employeeId}/learning-progress", "/employees/{employeeId}/learning-completions"} {
		if !strings.Contains(contract, "\n  "+path+":\n") {
			t.Errorf("missing skill-catalog path %q", path)
		}
	}

	definitions := collectComponentDefinitions(contract)
	refPattern := regexp.MustCompile(`\$ref: "#/components/(schemas|parameters|responses)/([^"]+)"`)
	for _, match := range refPattern.FindAllStringSubmatch(contract, -1) {
		key := match[1] + "/" + match[2]
		if !definitions[key] {
			t.Errorf("unresolved local ref %q", match[0])
		}
	}
}

func collectComponentDefinitions(contract string) map[string]bool {
	result := map[string]bool{}
	sectionPattern := regexp.MustCompile(`^  (schemas|parameters|responses):$`)
	definitionPattern := regexp.MustCompile(`^    ([A-Za-z][A-Za-z0-9]*):`)
	section := ""
	scanner := bufio.NewScanner(strings.NewReader(contract))
	for scanner.Scan() {
		line := scanner.Text()
		if match := sectionPattern.FindStringSubmatch(line); match != nil {
			section = match[1]
			continue
		}
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") {
			section = ""
		}
		if section != "" {
			if match := definitionPattern.FindStringSubmatch(line); match != nil {
				result[section+"/"+match[1]] = true
			}
		}
	}
	return result
}
