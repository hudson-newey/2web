import { defineConfig } from "vite";
import dts from "vite-plugin-dts";

export default defineConfig({
  appType: "mpa",
  plugins: [dts()],
  build: {
    outDir: "./dist",
    copyPublicDir: false,
    rollupOptions: {
      external: ["vite", "happy-dom", "express", "node", /node:/],
    },
    lib: {
      entry: {
        index: "./index.ts",
        animations: "./animations/index.ts",
        iron: "./iron/index.ts",
        "named-strings": "./named-strings/index.ts",
        "pre-fetcher": "./pre-fetcher/index.ts",
        "route-guards": "./route-guards/index.ts",
        "std-utils": "./std-utils/index.ts",
        ssr: "./ssr/index.ts",
        state: "./state/index.ts",
        typescript: "./typescript/index.ts",
        "2js": "./2js/index.ts",
      },
      formats: ["es", "cjs"],
    },
  },
});
