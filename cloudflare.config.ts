import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "ai-rista-wasm",
    compatibilityDate: "2026-12-05",
  },
});
