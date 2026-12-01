import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    include: ["**/*.test.{ts,tsx}"],
    exclude: [".next/**", "node_modules/**"],
    environment: "node",
  },
});
