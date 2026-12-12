import fs from "node:fs";
import path from "node:path";
import { defineConfig, Plugin } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ command, mode }) => {
  const templateName = command === "serve" || mode === "development"
    ? "index.template.dev.html"
    : "index.template.html";

  const htmlOutputPlugin: Plugin = {
    name: "quickshare-html-output",
    writeBundle(options) {
      const outDir = options.dir || path.resolve(__dirname, "../../../static/public");
      const nestedHtml = path.join(outDir, "build/template", templateName);
      const indexHtml = path.join(outDir, "index.html");

      if (fs.existsSync(nestedHtml)) {
        fs.copyFileSync(nestedHtml, indexHtml);
        fs.rmSync(path.join(outDir, "build"), { recursive: true, force: true });
      }
    },
  };

  return {
    plugins: [react(), htmlOutputPlugin],
    publicDir: command === "serve"
      ? path.resolve(__dirname, "../../../static/public")
      : false,
    build: {
      outDir: path.resolve(__dirname, "../../../static/public"),
      emptyOutDir: false,
      sourcemap: true,
      rollupOptions: {
        input: path.resolve(__dirname, "build/template", templateName),
        output: {
          entryFileNames: "js/[name]-[hash].bundle.js",
          chunkFileNames: "js/[name]-[hash].bundle.js",
          assetFileNames: "assets/[name]-[hash].[ext]",
        },
      },
    },
    resolve: {
      extensions: [".ts", ".tsx", ".js", ".json"],
    },
  };
});
