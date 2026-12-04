import { appConfig } from "@/config/app"

export type TicketPaperPreset = "4x6" | "80mm" | "a4"

export type TicketPrintPaper = {
  preset?: TicketPaperPreset
  width?: string
  height?: string
  margin?: string
}

export type PrintableTicketItem = {
  ticketNumber: string
  qrValue: string
}

export type PrintTicketReceiptOptions = {
  title?: string
  reference: string
  eventTitle?: string
  venue?: string
  startAt?: string
  totalFormatted: string
  channelLabel?: string
  customerName?: string
  tickets: PrintableTicketItem[]
  paper?: TicketPrintPaper
}

const PAPER_DIMENSIONS: Record<
  TicketPaperPreset,
  { width: string; height: string; margin: string }
> = {
  "4x6": { width: "4in", height: "6in", margin: "0.2in" },
  "80mm": { width: "80mm", height: "auto", margin: "4mm" },
  a4: { width: "210mm", height: "297mm", margin: "12mm" },
}

export function resolvePaperSpec(paper?: TicketPrintPaper) {
  const preset = paper?.preset ?? "4x6"
  const base = PAPER_DIMENSIONS[preset]
  return {
    width: paper?.width ?? base.width,
    height: paper?.height ?? base.height,
    margin: paper?.margin ?? base.margin,
  }
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;")
}

/**
 * Opens a dedicated print view formatted for standard 4x6 ticket stock
 * (or another configured paper preset) using the rendered QR SVGs from a container.
 */
export function printTicketReceipt(
  options: PrintTicketReceiptOptions,
  qrContainer?: HTMLElement | null,
) {
  const spec = resolvePaperSpec(options.paper)
  const pageSize =
    spec.height === "auto" ? spec.width : `${spec.width} ${spec.height}`

  const svgNodes = qrContainer
    ? Array.from(qrContainer.querySelectorAll("svg"))
    : []

  const ticketsHtml = options.tickets
    .map((tk, idx) => {
      const svgMarkup = svgNodes[idx]?.outerHTML ?? ""
      return `
        <div class="ticket">
          <div class="ticket-num">${escapeHtml(tk.ticketNumber)}</div>
          <div class="qr-wrap">${svgMarkup}</div>
          <div class="qr-token">${escapeHtml(tk.qrValue.slice(0, 18))}…</div>
        </div>
      `
    })
    .join("")

  const html = `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${escapeHtml(options.title ?? `${appConfig.name} Receipt #${options.reference}`)}</title>
  <style>
    @page {
      size: ${pageSize};
      margin: ${spec.margin};
    }
    * { box-sizing: border-box; }
    body {
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, sans-serif;
      color: #111827;
      margin: 0;
      padding: 0;
      width: 100%;
    }
    .sheet {
      border: 1px dashed #d1d5db;
      border-radius: 10px;
      padding: 14px;
    }
    .brand {
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.08em;
      text-transform: uppercase;
      color: #6b7280;
    }
    .ref {
      margin: 4px 0 2px;
      font-size: 18px;
      font-weight: 700;
    }
    .meta {
      font-size: 12px;
      color: #374151;
      margin: 2px 0;
    }
    .divider {
      border-top: 1px dashed #d1d5db;
      margin: 10px 0;
    }
    .tickets {
      display: grid;
      grid-template-columns: 1fr;
      gap: 10px;
    }
    .ticket {
      border: 1px solid #e5e7eb;
      border-radius: 8px;
      padding: 10px;
      text-align: center;
      page-break-inside: avoid;
    }
    .ticket-num {
      font-family: ui-monospace, monospace;
      font-size: 12px;
      font-weight: 700;
      margin-bottom: 6px;
    }
    .qr-wrap svg {
      width: 120px;
      height: 120px;
      display: inline-block;
    }
    .qr-token {
      font-family: ui-monospace, monospace;
      font-size: 10px;
      color: #6b7280;
      margin-top: 4px;
    }
  </style>
</head>
<body>
  <div class="sheet">
    <div class="brand">${escapeHtml(appConfig.name)} · Ticket Receipt</div>
    <div class="ref">#${escapeHtml(options.reference)}</div>
    ${options.eventTitle ? `<div class="meta"><strong>${escapeHtml(options.eventTitle)}</strong></div>` : ""}
    ${options.venue ? `<div class="meta">${escapeHtml(options.venue)}</div>` : ""}
    ${options.startAt ? `<div class="meta">${escapeHtml(options.startAt)}</div>` : ""}
    <div class="meta">Customer: ${escapeHtml(options.customerName || "Walk-in")} · ${escapeHtml(options.channelLabel ?? "POS / Cash")}</div>
    <div class="meta">Total Paid: <strong>${escapeHtml(options.totalFormatted)}</strong></div>
    <div class="divider"></div>
    <div class="tickets">${ticketsHtml || '<div class="meta">No tickets attached.</div>'}</div>
  </div>
</body>
</html>`

  const popup = window.open("", "_blank", "width=460,height=680")
  if (!popup) {
    window.print()
    return
  }
  popup.document.open()
  popup.document.write(html)
  popup.document.close()
  popup.focus()
  setTimeout(() => {
    popup.print()
    popup.close()
  }, 150)
}
