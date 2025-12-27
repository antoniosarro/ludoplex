import Gio from "gi://Gio"
import GLib from "gi://GLib"

const SOCKET_PATH = `${GLib.getenv("XDG_RUNTIME_DIR")}/ludoplex.sock`

interface IPCRequest {
  id: string
  action: string
  params?: Record<string, unknown>
}

interface IPCResponse {
  id: string
  success: boolean
  data?: unknown
  error?: {
    code: string
    message: string
    details?: string
  }
}

export interface ItemPosition {
  x: number
  y: number
  width: number
  height: number
}

export interface ScanResultItem {
  name: string
  raw_text: string
  confidence: number
  platinum?: number
  ducats?: number
  volume_today?: number
  volume_48h?: number
  position: ItemPosition
}

export interface ScanResult {
  items: ScanResultItem[]
  raw_text: string
  region: string
  captured_at: string
  processed_in_ms: number
  screen_width: number
  screen_height: number
}

let requestCounter = 0

function generateId(): string {
  return `ui-${Date.now()}-${requestCounter++}`
}

export async function sendRequest(
  action: string,
  params?: Record<string, unknown>
): Promise<IPCResponse> {
  return new Promise((resolve, reject) => {
    try {
      const socketAddress = Gio.UnixSocketAddress.new(SOCKET_PATH)
      const client = new Gio.SocketClient()
      const connection = client.connect(socketAddress, null)
      if (!connection) {
        reject(new Error("Failed to connect to daemon"))
        return
      }

      const request: IPCRequest = {
        id: generateId(),
        action,
        params,
      }

      const outputStream = connection.get_output_stream()
      const inputStream = connection.get_input_stream()

      const requestStr = JSON.stringify(request) + "\n"
      const bytes = new TextEncoder().encode(requestStr)
      outputStream.write(bytes, null)

      const dataInputStream = Gio.DataInputStream.new(inputStream)
      const [line] = dataInputStream.read_line_utf8(null)

      if (line) {
        const response: IPCResponse = JSON.parse(line)
        resolve(response)
      } else {
        reject(new Error("Empty response from daemon"))
      }

      connection.close(null)
    } catch (error) {
      reject(error)
    }
  })
}

export async function ping(): Promise<boolean> {
  try {
    const response = await sendRequest("ping")
    return response.success
  } catch {
    return false
  }
}

export async function scanReward(): Promise<ScanResult | null> {
  try {
    const response = await sendRequest("scan_reward")
    if (response.success && response.data) {
      return response.data as ScanResult
    }
    return null
  } catch (error) {
    console.error("Scan failed:", error)
    return null
  }
}

export async function scan(region: string): Promise<ScanResult | null> {
  try {
    const response = await sendRequest("scan", { region })
    if (response.success && response.data) {
      return response.data as ScanResult
    }
    return null
  } catch (error) {
    console.error("Scan failed:", error)
    return null
  }
}

export async function getPrice(itemName: string): Promise<unknown> {
  try {
    const response = await sendRequest("get_price", { item_name: itemName })
    return response.success ? response.data : null
  } catch {
    return null
  }
}

export async function searchItems(
  query: string,
  limit = 10
): Promise<unknown[]> {
  try {
    const response = await sendRequest("search_items", { query, limit })
    if (response.success && response.data) {
      const data = response.data as { items: unknown[] }
      return data.items || []
    }
    return []
  } catch {
    return []
  }
}

export async function getCacheStats(): Promise<unknown> {
  try {
    const response = await sendRequest("get_cache_stats")
    return response.success ? response.data : null
  } catch {
    return null
  }
}

export async function refreshCache(): Promise<boolean> {
  try {
    const response = await sendRequest("refresh_cache")
    return response.success
  } catch {
    return false
  }
}

export default {
  sendRequest,
  ping,
  scanReward,
  scan,
  getPrice,
  searchItems,
  getCacheStats,
  refreshCache,
}
