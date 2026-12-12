{
  // The field's pattern owns syntax. Compare magnitudes as text so neither
  // rounding nor normalization changes the digits submitted to the server.
  function validate(field, reset = false) {
    if (!(field instanceof HTMLInputElement) || field.type !== "text") return
    if (!field.hasAttribute("data-tram-integer")) return

    field.setCustomValidity("")
    const value = reset ? field.defaultValue : field.value
    if (!/^[+-]?[0-9]+$/.test(value)) return

    const negative = value.startsWith("-")
    const limit = negative ? "9223372036854775808" : "9223372036854775807"
    const digits = value.replace(/^[+-]?0*/, "")
    if (digits.length > limit.length || (digits.length === limit.length && digits > limit)) {
      field.setCustomValidity(negative
        ? `Enter a number no less than -${limit}.`
        : `Enter a number no greater than ${limit}.`)
    }
  }

  document.addEventListener("input", ({ target }) => validate(target))

  // Reset fires before the browser restores default values and emits no input.
  document.addEventListener("reset", event => {
    if (event.defaultPrevented || !(event.target instanceof HTMLFormElement)) return
    for (const field of event.target.elements) validate(field, true)
  })
}
