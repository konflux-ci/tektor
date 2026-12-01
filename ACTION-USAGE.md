# Using Tektor GitHub Action in Other Repositories

This document explains how to use the Tektor GitHub Action in other repositories without publishing it to the GitHub Marketplace.

## Method 1: Direct Repository Reference ⭐ Recommended

Reference the action directly from your workflow:

```yaml
name: Validate Tekton Resources
on:
  pull_request:
    paths:
      - '**/*.yaml'
      - '**/*.yml'

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Get changed files
        id: changed-files
        uses: tj-actions/changed-files@v44
        with:
          files: |
            **/*.yaml
            **/*.yml

      - name: Checkout Tektor action
        uses: actions/checkout@v4
        with:
          repository: konflux-ci/tektor
          path: .github/actions/tektor
          ref: main  # Use specific tag for stability

      - name: Validate Tekton resources
        uses: ./.github/actions/tektor
        env:
          CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
        with:
          fail-on-error: true
          verbose: true
          task-dir: path/to/local/tasks
          params: |
            taskGitUrl=https://github.com/tektoncd/catalog
            gitRevision=main
          pac-params: |
            revision=main
            branch=development
```

## Method 2: Reusable Workflow ⭐ Best Practice

Use the reusable workflow (requires the workflow to be in a public repo or same organization):

```yaml
name: Validate Tekton Resources
on:
  pull_request:
    paths:
      - '**/*.yaml'
      - '**/*.yml'

jobs:
  validate-tekton:
    uses: konflux-ci/tektor/.github/workflows/validate-tekton-reusable.yml@main
    with:
      fail-on-error: true
      verbose: true
      file-patterns: '**/*.yaml,**/*.yml'
```

## Remote Resolution and Security

The `allow-remote-resolvers` input defaults to **`false`**. This disables network
fetches by the Tekton bundle/git resolvers and by PaC Task/Pipeline annotations,
including annotations on other PipelineRuns found in `.tekton` during preprocessing.
Embedded Tasks, PaC definitions already available in `.tekton`, and named Tasks
found with `task-dir` can still be used. PaC annotation fetching is disabled as a
whole, including local file paths handled by that mechanism. Bundle/git Task
references require the opt-in below; missing PaC Task/Pipeline definitions cause
validation errors, not silently skipped checks.
As with other validation errors, `fail-on-error: false` reports the errors without
failing the Action step.

This is a change from the previous behavior, which fetched remote references
unconditionally. To restore that behavior **for trusted input only**:

```yaml
- name: Validate trusted Tekton resources
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    allow-remote-resolvers: true
    verbose: true
```

Enabling remote resolution allows URLs and registry references from the input YAML
and substituted parameters to direct requests using the runner's network access.
The bundle resolver can use configured registry credentials; credentials are
selected for the destination registry, not sent indiscriminately to every host.
The opt-in does not restrict destinations, protocols, or redirects.

Keep this disabled for untrusted PR content, especially on self-hosted runners or
in `pull_request_target` workflows with secrets or privileged tokens. Do not derive
the opt-in from PR-controlled data. Even an ephemeral GitHub-hosted runner is not
a reason to treat arbitrary input as trusted. Use embedded/local definitions for
untrusted validation, or run opted-in validation only on trusted input with
appropriately isolated networking and credentials.

This setting controls resource resolution; it is not a general sandbox for running
PR code. In particular, do not check out and execute a PR's modified copy of this
Action or its scripts in a privileged workflow.

## Parameter Support

Tektor supports two types of parameters to customize validation behavior:

### Runtime Parameters (`params`)

Runtime parameters are used for Tekton parameter substitution within your pipeline and task definitions. These help resolve parameter references like `$(params.paramName)` during validation. Use the multi-line format with one parameter per line:

```yaml
- name: Validate Tekton resources
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    params: |
      taskGitUrl=https://github.com/tektoncd/catalog
      gitRevision=main
      imageTag=v1.0.0
```

### PaC Template Parameters (`pac-params`)

PaC (Pipelines as Code) template parameters are used for PaC template substitution and preprocessing before validation. Use the multi-line format with one parameter per line:

```yaml
- name: Validate Tekton resources
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    pac-params: |
      revision=main
      branch=development
      environment=staging
```

### Using Both Parameter Types

You can use both parameter types together for comprehensive validation:

```yaml
- name: Validate Tekton resources with parameters
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    fail-on-error: true
    verbose: true
    params: |
      taskGitUrl=https://github.com/tektoncd/catalog
      gitRevision=main
    pac-params: |
      revision=main
      branch=development
```

### Local Task Directory (`task-dir`)

Use `task-dir` to tell Tektor where to recursively search for missing Tasks referenced by `taskRef.name` in your Pipeline when no resolver is specified. This is useful for testing or when Tasks are not yet available in a cluster or remote resolver.

```yaml
- name: Validate Tekton resources with local tasks
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    task-dir: ./tasks
    verbose: true
```

### Dynamic Parameter Values

Parameters can be dynamically set using GitHub Actions expressions:

```yaml
- name: Validate Tekton resources with dynamic params
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    params: |
      gitRevision=${{ github.sha }}
      branch=${{ github.ref_name }}
      taskGitUrl=${{ github.event.pull_request.head.repo.html_url }}
    pac-params: |
      revision=${{ github.event.pull_request.head.sha || github.sha }}
```

## Advanced Usage Examples

### With Custom Error Handling

```yaml
- name: Validate Tekton resources
  id: validate
  continue-on-error: true
  uses: ./.github/actions/tektor
  env:
    CHANGED_FILES: ${{ steps.changed-files.outputs.all_changed_files }}
  with:
    fail-on-error: false
    verbose: true
    params: |
      gitRevision=${{ github.sha }}
      repoUrl=${{ github.event.repository.clone_url }}

- name: Comment on PR if validation failed
  if: steps.validate.outputs.validation-errors != '0'
  uses: actions/github-script@v7
  with:
    script: |
      github.rest.issues.createComment({
        issue_number: context.issue.number,
        owner: context.repo.owner,
        repo: context.repo.repo,
        body: `⚠️ Tekton validation found ${steps.validate.outputs.validation-errors} error(s) in ${steps.validate.outputs.validated-files} file(s).`
      })
```
