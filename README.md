# Let Language Interpreter

Go interpreter for the Let language assignment. It scans, parses, and evaluates a
single expression, then prints the source, token queue, AST, result, and AST with
the environments recorded during evaluation.

## Run

From this directory:

```sh
go run .
```

Enter an example filename when prompted, such as `examples/let-shadowing.let`.
The assignment examples are also provided for both `if` branches:

- `examples/if-x-11.let` evaluates to `18`.
- `examples/if-x-10.let` evaluates to `16`.
- `examples/let-shadowing.let` evaluates to `-5`.

Run the tests with:

```sh
go test ./...
```
