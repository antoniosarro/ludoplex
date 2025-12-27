import { Astal, Gtk, Gdk } from "ags/gtk4"
import { createState, For } from "ags"
import app from "ags/gtk4/app"
import GLib from "gi://GLib"
import Cairo from "gi://cairo"
import { ItemPosition } from "../lib/ipc"

interface MarketPrice {
  platinum: number
  ducats: number
  volume_today: number
  volume_48h: number
}

interface DetectedItem {
  name: string
  raw_text: string
  confidence: number
  price?: MarketPrice
  position: ItemPosition
}

export interface ScanResult {
  items: DetectedItem[]
  raw_text: string
  region: string
  captured_at: string
  processed_in_ms: number
  screen_width: number
  screen_height: number
}

interface RewardItem extends DetectedItem {
  player_name?: string
  is_owned?: boolean
  is_selected?: boolean
  vaulted?: boolean | "partial"
  index?: number
}

const [visible, setVisible] = createState(false)
const [items, setItems] = createState<RewardItem[]>([])

let hideTimeout: number | null = null

function formatPlatinum(plat: number): string {
  if (plat >= 1000) {
    return `${(plat / 1000).toFixed(1)}k`
  }
  return Math.round(plat).toString()
}

function VaultedIndicator({ vaulted }: { vaulted: boolean | "partial" }) {
  return (
    <label
      cssClasses={["subtext"]}
      label={`Vaulted${vaulted === "partial" ? " (P)" : ""}`}
    />
  )
}

function RewardName({ name }: { name: string }) {
  return (
    <label
      cssClasses={["reward-name"]}
      label={name}
      wrap
      justify={Gtk.Justification.CENTER}
      halign={Gtk.Align.CENTER}
    />
  )
}

function PriceDisplay({ platinum, ducats }: { platinum: number; ducats: number }) {
  return (
    <box
      cssClasses={["reward-price"]}
      halign={Gtk.Align.CENTER}
      spacing={12}
    >
      <box spacing={4}>
        <label label={formatPlatinum(platinum)} />
        <image iconName="platinum" />
      </box>
      <box spacing={4}>
        <label label={String(ducats)} />
        <image iconName="ducat" />
      </box>
    </box>
  )
}

function SoldDisplay({ today, yesterday }: { today: number; yesterday: number }) {
  return (
    <box
      cssClasses={["reward-sold"]}
      orientation={Gtk.Orientation.VERTICAL}
      halign={Gtk.Align.CENTER}
    >
      <label label={`${today} sold last 24h`} />
      <label label={`${today + yesterday} sold last 48h`} />
    </box>
  )
}

function RewardCard({ item }: { item: RewardItem }) {
  const hasPrice = item.price && item.price.platinum > 0

  return (
    <box cssClasses={["reward-display"]} orientation={Gtk.Orientation.VERTICAL}>
      {/* Top indicator (vaulted) */}
      {item.vaulted ? (
        <VaultedIndicator vaulted={item.vaulted} />
      ) : (
        <label label=" " />
      )}

      {/* Item name - expands to fill space */}
      <box vexpand>
        <RewardName name={item.name} />
      </box>

      {/* Price display */}
      {hasPrice && (
        <PriceDisplay
          platinum={item.price!.platinum}
          ducats={item.price!.ducats}
        />
      )}

      {/* Sold stats */}
      {hasPrice && (
        <SoldDisplay
          today={item.price!.volume_today}
          yesterday={item.price!.volume_48h - item.price!.volume_today}
        />
      )}
    </box>
  )
}

function RewardCardWrapper({ item }: { item: RewardItem }) {
  // Use stored index to determine if first item
  const isFirst = item.index === 0
  return (
    <box
      cssClasses={["reward-wrapper"]}
      marginStart={isFirst ? 0 : 7}
    >
      <RewardCard item={item} />
    </box>
  )
}

function Spacer() {
  // This pushes the rewards down to align with in-game items
  return <box vexpand cssClasses={["spacer"]} />
}

function RewardsDisplay() {
  return (
    <box
      cssClasses={["rewards-container"]}
      halign={Gtk.Align.CENTER}
      homogeneous
    >
      <For each={items}>
        {(item) => <RewardCardWrapper item={item} />}
      </For>
    </box>
  )
}

export function FissureOverlay(gdkmonitor: Gdk.Monitor) {
  return (
    <window
      name="wfinfo-fissure"
      cssClasses={["FissureOverlay"]}
      gdkmonitor={gdkmonitor}
      exclusivity={Astal.Exclusivity.IGNORE}
      layer={Astal.Layer.OVERLAY}
      anchor={Astal.WindowAnchor.TOP | Astal.WindowAnchor.BOTTOM}
      visible={visible}
      application={app}
      keymode={Astal.Keymode.NONE}
      onRealize={(self) => {
        // Make window click-through using input region
        const surface = self.get_surface()
        if (surface && typeof surface.set_input_region === "function") {
          try {
            // GTK4 uses Cairo.Region for input shapes
            const emptyRegion = new Cairo.Region()
            surface.set_input_region(emptyRegion)
          } catch (e) {
            console.log("Could not set input region:", e)
          }
        }
      }}
    >
      <box orientation={Gtk.Orientation.VERTICAL}>
        <Spacer />
        <RewardsDisplay />
      </box>
    </window>
  )
}

export function showOverlay(scanResult?: ScanResult) {
  console.log("showOverlay called", scanResult)

  if (scanResult) {
    const rewardItems: RewardItem[] = scanResult.items.map((item, idx) => ({
      ...item,
      vaulted: false,
      index: idx,
    }))
    setItems(rewardItems)
  }

  // Clear any existing timeout
  if (hideTimeout !== null) {
    GLib.source_remove(hideTimeout)
    hideTimeout = null
  }

  setVisible(true)
  console.log("Overlay visible")

  // Auto-hide after 10 seconds
  hideTimeout = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 10000, () => {
    hideOverlay()
    return GLib.SOURCE_REMOVE
  })
}

export function hideOverlay() {
  console.log("hideOverlay called")
  setVisible(false)
  if (hideTimeout !== null) {
    GLib.source_remove(hideTimeout)
    hideTimeout = null
  }
}

export function showDemo() {
  console.log("showDemo called")

  const demoItems: RewardItem[] = [
    {
      name: "Hildryn Prime Systems Blueprint",
      raw_text: "Hildryn Prime Systems Blueprint",
      confidence: 95,
      price: { platinum: 45, ducats: 45, volume_today: 25, volume_48h: 66 },
      position: { x: 0, y: 0, width: 180, height: 120 },
      vaulted: true,
      index: 0,
    },
    {
      name: "Forma Blueprint",
      raw_text: "Forma Blueprint",
      confidence: 98,
      price: { platinum: 5, ducats: 0, volume_today: 120, volume_48h: 240 },
      position: { x: 0, y: 0, width: 180, height: 120 },
      vaulted: false,
      index: 1,
    },
    {
      name: "Braton Prime Barrel",
      raw_text: "Braton Prime Barrel",
      confidence: 92,
      price: { platinum: 15, ducats: 15, volume_today: 19, volume_48h: 46 },
      position: { x: 0, y: 0, width: 180, height: 120 },
      vaulted: "partial",
      index: 2,
    },
    {
      name: "Paris Prime Lower Limb",
      raw_text: "Paris Prime Lower Limb",
      confidence: 90,
      price: { platinum: 8, ducats: 15, volume_today: 5, volume_48h: 23 },
      position: { x: 0, y: 0, width: 180, height: 120 },
      vaulted: false,
      index: 3,
    },
  ]

  if (hideTimeout !== null) {
    GLib.source_remove(hideTimeout)
    hideTimeout = null
  }

  setItems(demoItems)
  setVisible(true)

  console.log("Demo visible")

  // Auto-hide after 12 seconds for demo
  hideTimeout = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 12000, () => {
    hideOverlay()
    return GLib.SOURCE_REMOVE
  })
}

export default FissureOverlay