const DB_NAME = "TicketFlowOffline"
const DB_VERSION = 1
const STORE_NAME = "pendingValidations"

type PendingValidation = {
  id: string
  qrToken: string
  eventId?: string
  attemptedAt: string
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === "undefined") {
      reject(new Error("IndexedDB is not available"))
      return
    }
    const req = indexedDB.open(DB_NAME, DB_VERSION)
    req.onupgradeneeded = () => {
      req.result.createObjectStore(STORE_NAME, { keyPath: "id" })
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
