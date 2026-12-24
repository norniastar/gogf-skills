# GoFrame Skills

GoFrame Skills is an AI skill set tailored for the GoFrame framework, designed to enable AI to produce accurate GoFrame code. It provides:

- 📚 **Comprehensive Documentation**: Covers core components including CLI management, configuration, logging, error handling, database ORM, and more — with design overviews, usage guides, best practices, and caveats.
- 💡 **Rich Practical Examples**: Includes code examples for various project types such as HTTP services and gRPC microservices to help you get started quickly.
- 🤖 **AI-Powered Development**: Empowers AI to deeply understand GoFrame conventions and best practices, generating high-quality, production-ready code.

> This repository is a fork of [gogf/skills](https://github.com/gogf/skills). It regenerates the bundled documentation from gf-site and gogf/examples, records the upstream commits in the indexes, and rewrites `SKILL.md` along Anthropic's [Agent Skills best practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices): only what an agent cannot read from the project, the commands that check the work, and what to do when a task does not go as planned.

## What's inside

| Path | Purpose |
| --- | --- |
| [`skills/goframe-v2/SKILL.md`](skills/goframe-v2/SKILL.md) | What the agent reads first: workflow, project layout, ORM/error conventions and how to verify changes |
| [`skills/goframe-v2/references/`](skills/goframe-v2/references/README.MD) | Official GoFrame documentation (Chinese), with one index per topic |
| [`skills/goframe-v2/examples/`](skills/goframe-v2/examples/README.MD) | Complete example projects from gogf/examples |

The agent loads only the skill's name and description until a task needs it, then opens individual documents and examples on demand.

## Installation

```bash
npx skills add github.com/norniastar/gogf-skills -g
```

To install for Claude Code by hand, copy `skills/goframe-v2` into `~/.claude/skills/` (all projects) or `.claude/skills/` in a project.

## Check Updates

```bash
npx skills check
```

## Install Updates

```bash
npx skills update
```

## Usage Example

> ℹ️ Use a current frontier coding model. Prompts that name the expected result (endpoints, tables, how to check it) work best.

### Create a new project with GoFrame skills

Prompt example:

```text
Build a user service with GoFrame, designed with RESTful API interfaces and featuring basic CRUD operations.
```

![Create a new project with GoFrame skills in Copilot](.github/assets/img.png)

### Create a new feature with GoFrame skills

Prompt example:

```text
Add JWT authentication to the project. Only users logged in with valid credentials can access protected endpoints like /user/profile for personal information.
```

![Create a new feature with GoFrame skills in Copilot](.github/assets/image2.png)

## Regenerating the skill

`references/` and `examples/` are generated; edit [`SKILL.tpl.md`](SKILL.tpl.md) and the generator, not the output.

```bash
make sources   # clone or update gogf/gf-site (docs) and gogf/examples into .upstream/
make skills    # regenerate skills/goframe-v2 and run the checks
make test      # gofmt, go vet, go test: front matter, template sync, every relative link
```
