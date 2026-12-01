# AI tool specs

`01_tool_specs.nflow` shows how a typed NFlow pipeline becomes a model-ready function declaration. The AI adapter derives the function name, description, strict argument schema, and host-only result schema from the pipeline metadata and `@schema` declarations.

Run it with:

```bash
nflow run ai/01_tool_specs.nflow
```

It needs no provider credentials and makes no model call. On first run, Flow resolves the pinned `github.com/nexssp/ai@v0.13.0` module. The output is a typed tool-spec declaration only: it does not execute the declared pipeline or dispatch a model's tool call. The application host remains responsible for authorizing and dispatching tool calls.
