import { connectStreamSource, disconnectStreamSource } from "./turbo.js"

const firstRetry = 250
const maxRetry = 8000
const stableAfter = 8000

class TramStream extends HTMLElement {
  static observedAttributes = ["src"]
  #socket
  #timer
  #delay = firstRetry

  connectedCallback() {
    addEventListener("pagehide", this.#stop)
    addEventListener("pageshow", this.#start)
    this.#start()
  }

  disconnectedCallback() {
    removeEventListener("pagehide", this.#stop)
    removeEventListener("pageshow", this.#start)
    this.#stop()
  }

  attributeChangedCallback() {
    this.#stop()
    if (this.isConnected) this.#start()
  }

  #start = (event) => {
    if (event && !event.persisted) return
    const src = this.getAttribute("src")
    if (!src || this.#socket || !this.isConnected) return

    const url = new URL(src, location.href)
    if (url.origin !== location.origin || url.protocol !== location.protocol) return
    if (url.username || url.password || url.hash) return
    url.protocol = location.protocol === "https:" ? "wss:" : "ws:"

    const socket = new WebSocket(url)
    this.#socket = socket
    connectStreamSource(socket)
    let openedAt
    socket.onopen = () => { openedAt = performance.now() }
    socket.onclose = () => {
      disconnectStreamSource(socket)
      this.#socket = null
      // Every connection gets a snapshot, even one that drops immediately.
      if (openedAt !== undefined && performance.now() - openedAt >= stableAfter) this.#delay = firstRetry
      const jitter = Math.floor(Math.random() * this.#delay)
      this.#timer = setTimeout(this.#start, this.#delay + jitter)
      this.#delay = Math.min(2 * this.#delay, maxRetry / 2)
    }
  }

  #stop = () => {
    clearTimeout(this.#timer)
    this.#delay = firstRetry
    const socket = this.#socket
    if (!socket) return
    this.#socket = null
    socket.onclose = socket.onopen = null
    disconnectStreamSource(socket)
    socket.close()
  }
}

customElements.define("tram-stream", TramStream)

// A frame response and a stream snapshot can arrive in either order.
// Compare when Turbo renders, after its next repaint. The revision travels
// inside the target because an update replaces only the target's children.
const listSelector = "[data-tram-versioned], [data-tram-append-only]"
const countItems = root => root.querySelectorAll("[data-tram-item]").length

function revision(root) {
  const value = root.firstElementChild?.getAttribute("data-tram-revision")
  return /^\d+$/.test(value) ? BigInt(value) : null
}

function keepCurrent(current, next) {
  if (!current.hasAttribute("data-tram-versioned")) return countItems(current) > countItems(next)
  const before = revision(current)
  const after = revision(next)
  return before !== null && (after === null || before >= after)
}

addEventListener("turbo:before-stream-render", ({ detail }) => {
  const { newStream, render } = detail
  if (newStream.action !== "update" || !newStream.target) return
  detail.render = stream => {
    const list = document.getElementById(stream.target)
    if (list?.matches(listSelector) && keepCurrent(list, stream.templateElement.content)) return
    return render(stream)
  }
})

// Only an explicitly marked, public draft can follow a frame submission.
const draftSelector = "textarea[data-tram-draft]"
const submitted = new WeakMap()

addEventListener("turbo:submit-start", ({ target, detail }) => {
  const field = target.querySelector(draftSelector)
  if (field) submitted.set(field, detail.formSubmission.body.get(field.name))
})

addEventListener("turbo:before-frame-render", ({ target, detail }) => {
  if (!target.querySelector(listSelector)) return
  const { render } = detail
  detail.render = (frame, incoming) => {
    const current = frame.querySelector(listSelector)
    const next = incoming.querySelector(listSelector)
    if (!current?.id || current.id !== next?.id) return render(frame, incoming)
    if (keepCurrent(current, next)) next.replaceWith(current.cloneNode(true))

    const field = frame.querySelector(draftSelector)
    const replacement = incoming.querySelector(draftSelector)
    if (!submitted.has(field) || field.name !== replacement?.name || field.value === submitted.get(field)) {
      return render(frame, incoming)
    }
    const focused = document.activeElement === field
    replacement.value = field.value
    replacement.setSelectionRange(field.selectionStart, field.selectionEnd, field.selectionDirection)
    render(frame, incoming)
    if (focused) replacement.focus({ preventScroll: true })
  }
})
