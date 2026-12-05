import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "rista-wasm-prototype",
    compatibilityDate: "2026-12-05",
  },
});
