# Turbo

`turbo.js` is the unchanged `package/dist/turbo.es2017-esm.js` from [@hotwired/turbo 8.0.23](https://registry.npmjs.org/@hotwired/turbo/-/turbo-8.0.23.tgz). The archive has SHA-256 `dfd8a76b28885c010564d828cb21c63f82aeb68b1cd00006152f26c73cae6daa`. [TURBO-LICENSE](https://github.com/hotwired/turbo/blob/v8.0.23/MIT-LICENSE) comes from the same tag. Tram includes that notice when serving the module.

Turbo [bundles Idiomorph 0.7.4](https://github.com/hotwired/turbo/blob/v8.0.23/yarn.lock#L1885-L1888) under the [Zero-Clause BSD license](https://github.com/bigskysoftware/idiomorph/blob/v0.7.4/LICENSE).

On upgrade, verify the release and its integrity, replace the file and notice from that version, update the source and digest above, and run `go run ./internal/check browser`. No package manager is required to build or run an app.

Tram appends its own [integer.js](integer.js) in a separate scope when serving `/_tram/turbo.js`. The ETag covers the full response. Use `data-tram-integer` on a text input with a decimal pattern such as `pattern="[+\-]?[0-9]+"`. The browser checks syntax and the script checks the signed 64-bit range on input and reset. The server still validates every submission.

The module includes [submit.js](submit.js). A [nested form](../../REFERENCE.md#wait-for-an-invoice-to-appear) opts in with a hidden `data-tram-submitting` status inside the form. Keep Turbo’s response handling. Its `turbo:submit-end` event can arrive before a frame has read the response body. Test the gap after an upgrade with [the benchmark](../../internal/check/pending_comment.go) and a matching CLI.
