import { defineConfig } from "blume";

export default defineConfig({
  title: "Task API",
  description:
    "A small, production-shaped REST API for managing tasks, written in Go with PostgreSQL.",
  github: {
    owner: "denysdovzhenko",
    repo: "task-api",
    branch: "main",
    dir: "docs-site",
  },
  theme: { accent: "teal", mode: "system" },
  navigation: {
    // The /api tab is what surfaces the generated reference and scopes its
    // operations sidebar — without it the OpenAPI pages build but never appear
    // in the nav.
    tabs: [
      { label: "Guide", path: "/" },
      { label: "API Reference", path: "/api" },
    ],
    // The sidebar is generated from the content tree so the OpenAPI operation
    // pages weave into it; ordering and group titles come from the `meta.ts`
    // files under docs/.
  },
  // openapi.json is generated from ../docs/swagger.json by `npm run spec`,
  // which runs automatically before `dev` and `build`.
  openapi: {
    enabled: true,
    route: "/api",
    sources: [{ label: "Task API v1", spec: "./openapi.json" }],
  },
  search: { provider: "orama" },
});
