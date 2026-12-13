# Contributing

Thanks for reading the stories with us.

- **Bugs and ideas:** open an issue with a template. Say which SDK, the command or call, what you expected and what you
  got. A level that does not match the site is a bug: include the story key and the time (UTC).
- **Pull requests:** keep every SDK in step. A change to the index maths or the order plan lands in TypeScript, Python,
  Go and Rust together, with a test in each.
- **Tests:**
  - `cd sdk/typescript && npm install && npm run build && npm test`
  - `PYTHONPATH=sdk/python python -m pytest -q sdk/python/tests`
  - `cd sdk/go && go test ./...`
  - `cd sdk/rust && cargo test`
- **Style:** plain English in docs and messages, and no new runtime dependency without a reason in the PR.
