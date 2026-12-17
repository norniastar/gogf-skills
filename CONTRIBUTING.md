# Contributing

Thanks for taking the time to contribute!

## Issues

- Search existing issues before opening a new one.
- For a wrong or missing instruction, include the prompt you used, what the agent did, and what you expected.

## Pull requests

Open pull requests against `main`.

- `skills/goframe-v2/SKILL.md`, `references/` and `examples/` are generated. Change [SKILL.tpl.md](SKILL.tpl.md) or the generator (`main.go`, `references/`, `examples/`, `internal/`), then run `make skills`.
- Documentation fixes belong upstream in [gogf/gf-site](https://github.com/gogf/gf-site); example fixes in [gogf/examples](https://github.com/gogf/examples). They reach this repository on the next `make sources && make skills`.
- Keep `SKILL.md` short: add a line only for what an agent cannot find by reading the docs or the project's code, or for a mistake you have had to correct more than once.
- Try the changed skill on a real task in a GoFrame project before opening the pull request, and run `make test`; it must pass.
