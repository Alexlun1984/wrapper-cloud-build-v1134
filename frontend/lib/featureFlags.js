const DEFAULT_FLAGS = Object.freeze({
  practiceRequestsBoard: true,
  learningTests: true,
  unicraftCatalog: true,
});

let cachedFlags = { ...DEFAULT_FLAGS };
let loadPromise = null;

export function getDefaultFeatureFlags() {
  return { ...DEFAULT_FLAGS };
}

export function getCachedFeatureFlags() {
  return cachedFlags;
}

export async function loadFeatureFlags(repository, { force = false } = {}) {
  if (!force && loadPromise) return loadPromise;
  loadPromise = (async () => {
    try {
      const response = await repository.getFeatureFlags();
      cachedFlags = { ...DEFAULT_FLAGS, ...(response.data || {}) };
    } catch {
      cachedFlags = { ...DEFAULT_FLAGS };
    }
    return cachedFlags;
  })();
  return loadPromise;
}

export function setCachedFeatureFlags(flags) {
  cachedFlags = { ...DEFAULT_FLAGS, ...(flags || {}) };
  return cachedFlags;
}
