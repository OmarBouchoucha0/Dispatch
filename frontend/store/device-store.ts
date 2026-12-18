import { create } from "zustand"
import { API_URL, apiFetch } from "@/lib/api"

export type Device = {
  id: string
  name: string
  created_at: string
}

type DeviceStore = {
  devices: Device[]
  loading: boolean
  error: string | null
  sync: () => Promise<void>
  createDevice: (name: string) => void
  renameDevice: (id: string, name: string) => void
  updateDevice: (id: string, fields: { name?: string; created_at?: string }) => Promise<void>
  deleteDevice: (id: string) => Promise<void>
  deleteDeviceLocal: (id: string) => void
  pendingDeviceName: string | null
  setPendingDeviceName: (name: string | null) => void
  clear: () => void
}

// crypto.randomUUID() is only available in secure contexts, so it is missing
// when the app is served over plain HTTP on a LAN IP (e.g. 192.168.x.x).
function newLocalId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return `local-${crypto.randomUUID()}`
  }

  const bytes = new Uint8Array(16)
  if (typeof crypto !== "undefined" && typeof crypto.getRandomValues === "function") {
    crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i++) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80

  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("")
  return `local-${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

export const useDeviceStore = create<DeviceStore>()(
  (set, get) => ({
    devices: [],
    loading: false,
    error: null,

    sync: async () => {
      set({ loading: true, error: null })

      try {
        const res = await apiFetch(`${API_URL}/device`, {
          method: "GET",
        })

        if (!res.ok) {
          throw new Error("Failed to fetch device")
        }

        const devices: Device[] = await res.json()
        set({ devices: devices ?? [] })
      } catch (err) {
        set({
          error:
            err instanceof Error ? err.message : "Unknown error",
        })
      } finally {
        set({ loading: false })
      }
    },

    createDevice: (name) => {
      const state = useDeviceStore.getState()
      const existingNames = new Set(state.devices.map((d) => d.name))
      let finalName = name
      let counter = 2
      while (existingNames.has(finalName)) {
        finalName = `${name} (${counter})`
        counter++
      }

      const id = newLocalId()
      set((state) => ({
        devices: [
          ...state.devices,
          { id, name: finalName, created_at: new Date().toISOString() },
        ],
      }))
    },

  renameDevice: (id, name) =>
    set((state) => ({
      devices: state.devices.map((d) =>
        d.id === id ? { ...d, name } : d
      ),
    })),

  updateDevice: async (id, fields) => {
    const res = await apiFetch(`${API_URL}/device/${id}`, {
      method: "PUT",
      body: JSON.stringify(fields),
    })
    if (!res.ok) throw new Error(await res.text() || "Failed to update device")
    await get().sync()
  },

  deleteDevice: async (id) => {
    const res = await apiFetch(`${API_URL}/device/${id}`, {
      method: "DELETE",
    })
    if (!res.ok) throw new Error(await res.text() || "Failed to delete device")
    await get().sync()
  },

  deleteDeviceLocal: (id) =>
    set((state) => ({
      devices: state.devices.filter((d) => d.id !== id),
    })),

    pendingDeviceName: null,

    setPendingDeviceName: (name) =>
      set({ pendingDeviceName: name }),

    clear: () => set({ devices: [], loading: false, error: null, pendingDeviceName: null }),
  })
)
