const reportFileName =
  process.env.NEC_STRYKER_REPORT ?? "reports/mutation/mutation.json";

export default {
  testRunner: "vitest",
  coverageAnalysis: "perTest",
  concurrency: 2,
  inPlace: false,
  ignorePatterns: ["/tsconfig.json"],
  mutate: [
    "src/**/*.ts",
    "src/**/*.tsx",
    "!src/test/**",
    "!src/**/*.test.ts",
    "!src/**/*.test.tsx",
    "!src/**/*.spec.ts",
    "!src/**/*.spec.tsx",
    "!src/**/__tests__/**",
    "!src/**/*.d.ts",
  ],
  reporters: ["clear-text", "json"],
  jsonReporter: { fileName: reportFileName },
  thresholds: { high: 80, low: 80, break: 80 },
};
