import app from "ags/gtk4/app"
import style from "./style.scss"
import FissureOverlay, {
  showOverlay,
  hideOverlay,
  showDemo,
} from "./widget/FissureDisplay"
import ipc from "./lib/ipc"
import Gio from "gi://Gio"

async function trigger() {
  showOverlay()
  try {
    const isRunning = await ipc.ping()
    if (!isRunning) {
      console.error("Ludoplex daemon is not running")
      return
    }

    const result = await ipc.scanReward()
    if (result) {
      showOverlay({
        items: result.items,
        raw_text: result.raw_text,
        region: result.region,
        captured_at: result.captured_at,
        processed_in_ms: result.processed_in_ms,
        screen_width: result.screen_width,
        screen_height: result.screen_height,
      })
    }
  } catch (error) {
    console.error("Trigger failed:", error)
  }
}

async function quit() {
  console.log("Quitting Ludoplex...")
  try {
    await ipc.sendRequest("shutdown")
  } catch (e) {
    // Daemon might already be stopped
  }
  app.quit()
}

// Export to globalThis for external access
Object.assign(globalThis, { trigger, showDemo, hideOverlay, quit, ipc })

function setupActions() {
  // Scan action
  const scanAction = new Gio.SimpleAction({ name: "scan" })
  scanAction.connect("activate", () => trigger())
  app.add_action(scanAction)

  // Demo action
  const demoAction = new Gio.SimpleAction({ name: "demo" })
  demoAction.connect("activate", () => showDemo())
  app.add_action(demoAction)

  // Hide action
  const hideAction = new Gio.SimpleAction({ name: "hide" })
  hideAction.connect("activate", () => hideOverlay())
  app.add_action(hideAction)

  // Quit action
  const quitAction = new Gio.SimpleAction({ name: "quit" })
  quitAction.connect("activate", () => quit())
  app.add_action(quitAction)
}

app.start({
  css: style,
  requestHandler(argv: string[], res: (response: unknown) => void) {
    console.log("Request received:", argv)
    const command = argv[0] ?? ""

    switch (command) {
      case "showDemo":
      case "demo":
        console.log("Calling showDemo()")
        showDemo()
        res("ok: showed demo")
        break
      case "hideOverlay":
      case "hide":
        console.log("Calling hideOverlay()")
        hideOverlay()
        res("ok: hidden")
        break
      case "trigger":
      case "scan":
        console.log("Calling trigger()")
        trigger()
        res("ok: triggered")
        break
      case "quit":
        console.log("Quitting...")
        quit()
        res("ok: quitting")
        break
      default:
        console.log("Unknown command:", command)
        res(`error: unknown command "${command}"`)
    }
  },
  main() {
    setupActions()

    const monitors = app.get_monitors()
    console.log("Found monitors:", monitors.length)

    monitors.map((monitor, idx) => {
      console.log(`Creating overlay for monitor ${idx}`)
      return FissureOverlay(monitor)
    })

    console.log("Ludoplex UI started")
    console.log("Commands: ags request demo | hide | scan | quit")
  },
})