import { mkdir, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { createMockDataSet } from "../frontend/lib/api/adapters.js";

const scriptDirectory = dirname(fileURLToPath(import.meta.url));
const repositoryRoot = resolve(scriptDirectory, "..");
const fixtureDirectory = resolve(repositoryRoot, "data", "fixtures");
const dataSet = createMockDataSet();

await mkdir(fixtureDirectory, { recursive: true });
await Promise.all([
  writeFile(
    resolve(fixtureDirectory, "employees.json"),
    `${JSON.stringify(dataSet.employees, null, 2)}\n`,
    "utf8",
  ),
  writeFile(
    resolve(fixtureDirectory, "practical-tasks.json"),
    `${JSON.stringify(dataSet.practicalTasks, null, 2)}\n`,
    "utf8",
  ),
]);

console.log(
  `Exported ${dataSet.employees.length} employees and ${dataSet.practicalTasks.length} practical tasks to ${fixtureDirectory}`,
);
