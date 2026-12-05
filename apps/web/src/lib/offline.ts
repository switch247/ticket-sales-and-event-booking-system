const DB_NAME = "TicketFlowOffline"
const DB_VERSION = 2
const STORE_NAME = "pendingValidations"
const CONFLICTS_STORE = "offlineConflicts"

export type PendingValidation = {
  id: string
  qrToken: string
  eventId?: string
  attemptedAt: string
}

export type OfflineConflict = {
  id: string
  qrToken: string
  eventId?: string
  attemptedAt: string
  reason: string
  detectedAt: string
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === "undefined") {
      reject(new Error("IndexedDB is not available"))
      return
    }
    const req = indexedDB.open(DB_NAME, DB_VERSION)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        db.createObjectStore(STORE_NAME, { keyPath: "id" })
      }
      if (!db.objectStoreNames.contains(CONFLICTS_STORE)) {
        db.createObjectStore(CONFLICTS_STORE, { keyPath: "id" })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
}

export async function savePendingValidation(
  qrToken: string,
  eventId?: string,
): Promise<void> {
  const db = await openDB()
  const tx = db.transaction(STORE_NAME, "readwrite")
  const store = tx.objectStore(STORE_NAME)
  await new Promise<void>((resolve, reject) => {
    const item: PendingValidation = {
      id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
      qrToken,
      eventId,
      attemptedAt: new Date().toISOString(),
    }
    const r = store.add(item)
    r.onsuccess = () => resolve()
    r.onerror = () => reject(r.error)
  })
  db.close()
}

export async function getPendingValidations(): Promise<PendingValidation[]> {
  const db = await openDB()
  const tx = db.transaction(STORE_NAME, "readonly")
  const store = tx.objectStore(STORE_NAME)
  return new Promise((resolve, reject) => {
    const r = store.getAll()
    r.onsuccess = () => resolve(r.result ?? [])
    r.onerror = () => reject(r.error)
  })
}

export async function removePendingValidation(id: string): Promise<void> {
  const db = await openDB()
  const tx = db.transaction(STORE_NAME, "readwrite")
  const store = tx.objectStore(STORE_NAME)
  await new Promise<void>((resolve, reject) => {
    const r = store.delete(id)
    r.onsuccess = () => resolve()
    r.onerror = () => reject(r.error)
  })
  db.close()
}

export async function clearPendingValidations(): Promise<void> {
  const db = await openDB()
  const tx = db.transaction(STORE_NAME, "readwrite")
  const store = tx.objectStore(STORE_NAME)
  await new Promise<void>((resolve, reject) => {
    const r = store.clear()
    r.onsuccess = () => resolve()
    r.onerror = () => reject(r.error)
  })
  db.close()
}

export async function saveOfflineConflict(
  conflict: Omit<OfflineConflict, "id" | "detectedAt">,
): Promise<void> {
  const db = await openDB()
  const tx = db.transaction(CONFLICTS_STORE, "readwrite")
  const store = tx.objectStore(CONFLICTS_STORE)
  await new Promise<void>((resolve, reject) => {
    const item: OfflineConflict = {
      ...conflict,
      id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
      detectedAt: new Date().toISOString(),
    }
    const r = store.add(item)
    r.onsuccess = () => resolve()
    r.onerror = () => reject(r.error)
  })
  db.close()
}

export async function getOfflineConflicts(): Promise<OfflineConflict[]> {
  const db = await openDB()
  const tx = db.transaction(CONFLICTS_STORE, "readonly")
  const store = tx.objectStore(CONFLICTS_STORE)
  return new Promise((resolve, reject) => {
    const r = store.getAll()
    r.onsuccess = () => resolve(r.result ?? [])
    r.onerror = () => reject(r.error)
  })
}

export async function clearOfflineConflicts(): Promise<void> {
  const db = await openDB()
  const tx = db.transaction(CONFLICTS_STORE, "readwrite")
  const store = tx.objectStore(CONFLICTS_STORE)
  await new Promise<void>((resolve, reject) => {
    const r = store.clear()
    r.onsuccess = () => resolve()
    r.onerror = () => reject(r.error)
  })
  db.close()
}
