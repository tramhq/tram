{
  // Turbo has already collected the values. Keep text selectable, but
  // disable controls such as checkboxes that ignore readonly.
  function lock(form) {
    // Controls outside the form can outlive the frame replacement.
    for (const field of form.querySelectorAll("input, textarea, select, button")) {
      if (field.form !== form || field.type === "hidden" || field.type === "button") continue
      if (["text", "textarea", "search", "email", "tel", "url", "password", "number"].includes(field.type)) {
        field.readOnly = true
      } else {
        field.disabled = true
      }
    }
  }

  document.addEventListener("turbo:submit-start", ({ target: form }) => {
    if (!(form instanceof HTMLFormElement)) return
    const status = form.querySelector("[data-tram-submitting]")
    if (!status?.closest("turbo-frame")?.contains(form)) return

    // Turbo enables the submitter at the headers. Only the replacement
    // frame should supply an editable form, even on a validation error.
    lock(form)
    form.addEventListener("turbo:submit-end", () => lock(form), { once: true })
    form.addEventListener("submit", event => event.preventDefault())
    form.querySelector(":scope > [role=alert]")?.remove()
    status.hidden = false
    status.focus()
  })

  // Keep the submitted values and the link to check for a saved record.
  document.addEventListener("turbo:frame-missing", event => {
    const status = event.target.querySelector("[data-tram-submitting]:not([hidden])")
    if (status?.closest("turbo-frame") === event.target) event.preventDefault()
  })

  document.addEventListener("turbo:before-frame-render", ({ target: frame, detail }) => {
    const focused = document.activeElement
    if (!focused?.matches("[data-tram-submitting]") || focused.closest("turbo-frame") !== frame) return
    const form = detail.newFrame.querySelector("[data-tram-submitting]")?.closest("form")
    const alert = form?.querySelector(":scope > [role=alert]")
    if (!alert) return

    // Turbo applies autofocus a repaint later, when someone may already
    // be typing a correction. Move focus with the frame replacement.
    const { render } = detail
    detail.render = (current, incoming) => {
      const waiting = document.activeElement === focused
      render(current, incoming)
      if (waiting) {
        alert.tabIndex = -1
        alert.focus()
      }
    }
  })
}
