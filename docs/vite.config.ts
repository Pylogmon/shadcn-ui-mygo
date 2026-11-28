import { fileURLToPath, URL } from "node:url"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vite"

export default defineConfig({
  base: "./",
  define: { "process.env.NODE_ENV": JSON.stringify("production") },
  plugins: [tailwindcss()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  build: {
    outDir: "../build/docs/assets",
    emptyOutDir: false,
    license: { fileName: "licenses/frontend.md" },
    rolldownOptions: {
      onwarn(warning, handler) {
        if (warning.code !== "MODULE_LEVEL_DIRECTIVE") handler(warning)
      },
    },
    lib: {
      entry: "src/client.tsx",
      formats: ["es"],
      fileName: "site",
      cssFileName: "site",
    },
    minify: true,
  },
})
