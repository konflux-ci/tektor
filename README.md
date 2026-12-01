# Tektor

Why does this thing exist? Because I'm tired of finding out about problems with my Pipeline *after*
I run it.

It is written in go because that is the language used by the Tekton code base. It makes us not have
to re-invent the wheel to perform certain checks.

It currently supports the following:

* Verify PipelineTasks pass all required parameters to Tasks.
* Verify PipelineTasks pass known parameters to Tasks.
* Verify PipelineTasks pass parameters of expected types to Tasks.
* Verify PipelineTasks use known Task results.
* Resolve remote/local Tasks via
  [PaC resolver](https://docs.openshift.com/pipelines/1.11/pac/using-pac-resolver.html),
  [Bundles resolver](https://tekton.dev/docs/pipelines/bundle-resolver/), and embedded Task
  definitions.
* Resolve remote Tasks via [git resolver](https://tekton.dev/docs/pipelines/git-resolver/).
* Specify runtime parameters that may be used in resolver parameter values
* Resolve missing Tasks from a local directory with `--task-dir` when a `TaskRef` names a Task without a resolver

## CLI usage

Validate a Pipeline and search for referenced Tasks in a local directory tree:

```bash
tektor validate path/to/pipeline.yaml --task-dir path/to/tasks
```

### Remote resolvers and untrusted input

Remote resolution is **disabled by default** in both the CLI and the GitHub Action.
Embedded Tasks, local PaC definitions, and Tasks found with `--task-dir` remain
available without network resolution. Bundle/git Task references require the
opt-in below. PaC annotations are not fetched; referenced Tasks and Pipelines
must instead be available locally. Missing definitions cause validation errors,
not silently skipped checks.

For trusted input, explicitly enable bundle, git, and PaC annotation resolution:

```bash
tektor validate path/to/pipeline.yaml --allow-remote-resolvers
```

This restores the previous remote-resolution behavior, including use of configured
registry credentials. Resolver URLs and registry references come from the YAML
being validated (including substituted parameter values). Enabling this option
allows that input to direct requests using the process's network access and any
credentials used by the resolvers. It is not a host allow-list or a sandbox.

Do not enable it for untrusted pull-request content on a runner with access to
internal services or sensitive credentials. See [GitHub Action usage](ACTION-USAGE.md#remote-resolution-and-security)
for the corresponding Action input and CI guidance.

Future work:

* Verify workspace usage.
* Verify PipelineRun parameters match parameters from Pipeline definition.
* Verify results are used according to their defined types.
* Remove printf calls and use proper logging.
* Don't fail on first found error.
