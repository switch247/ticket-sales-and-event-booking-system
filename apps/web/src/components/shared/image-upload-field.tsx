import { ImagePlus, Link2, Loader2, Trash2, Upload } from "lucide-react"
import { useId, useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { apiFetch } from "@/lib/api"

type UploadResponse = {
  url: string
  key: string
  bucket: string
  mime_type: string
  size: number
}

type ImageUploadFieldProps = {
  value: string
  onChange: (nextUrl: string) => void
  category?: string
  label?: string
  description?: string
}

export function ImageUploadField({
  value,
  onChange,
  category = "events",
  label,
  description,
}: ImageUploadFieldProps) {
  const { t } = useTranslation()
  const inputId = useId()
  const [mode, setMode] = useState<"upload" | "url">("upload")
  const [uploading, setUploading] = useState(false)
  const [urlDraft, setUrlDraft] = useState(value)
  const [previewError, setPreviewError] = useState(false)

  async function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    e.target.value = ""
    if (!file) return
    if (!file.type.startsWith("image/")) {
      toast.error("Please select an image file (JPG, PNG, or WebP)")
      return
    }
    if (file.size > 5 * 1024 * 1024) {
      toast.error("Image must be smaller than 5 MB")
      return
    }

    setUploading(true)
    setPreviewError(false)
    try {
      const formData = new FormData()
      formData.append("file", file)
      formData.append("category", category)
      const res = await apiFetch<UploadResponse>("/uploads", {
        method: "POST",
        body: formData,
      })
      onChange(res.url)
      setUrlDraft(res.url)
      toast.success(
        t("events.imageUploaded", { defaultValue: "Cover image uploaded" }),
      )
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : t("events.imageUploadFailed", {
              defaultValue: "Failed to upload image",
            }),
      )
    } finally {
      setUploading(false)
    }
  }

  function handleApplyUrl() {
    const trimmed = urlDraft.trim()
    setPreviewError(false)
    onChange(trimmed)
  }

  return (
    <div className="space-y-3">
      {label ? <Label>{label}</Label> : null}

      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          size="sm"
          variant={mode === "upload" ? "default" : "outline"}
          onClick={() => setMode("upload")}
        >
          <Upload className="mr-1.5 h-3.5 w-3.5" />
          {t("events.uploadFile", { defaultValue: "Upload File" })}
        </Button>
        <Button
          type="button"
          size="sm"
          variant={mode === "url" ? "default" : "outline"}
          onClick={() => {
            setUrlDraft(value)
            setMode("url")
          }}
        >
          <Link2 className="mr-1.5 h-3.5 w-3.5" />
          {t("events.useImageUrl", { defaultValue: "Public URL" })}
        </Button>
        {value ? (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            className="text-destructive hover:text-destructive"
            onClick={() => {
              onChange("")
              setUrlDraft("")
              setPreviewError(false)
            }}
          >
            <Trash2 className="mr-1.5 h-3.5 w-3.5" />
            {t("common.remove", { defaultValue: "Remove" })}
          </Button>
        ) : null}
      </div>

      {mode === "upload" ? (
        <div className="flex items-center gap-3">
          <input
            id={inputId}
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            onChange={(e) => void handleFileChange(e)}
            disabled={uploading}
          />
          <label
            htmlFor={inputId}
            className="inline-flex cursor-pointer items-center gap-2 rounded-md border border-dashed border-input bg-muted/30 px-4 py-2.5 text-sm font-medium transition-colors hover:bg-muted/60"
          >
            {uploading ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <ImagePlus className="h-4 w-4 text-primary" />
            )}
            {uploading
              ? t("common.uploading", { defaultValue: "Uploading to storage..." })
              : t("events.chooseImage", {
                  defaultValue: "Choose JPG, PNG, or WebP (max 5 MB)",
                })}
          </label>
        </div>
      ) : (
        <div className="flex gap-2">
          <Input
            type="url"
            placeholder="https://example.com/cover.jpg"
            value={urlDraft}
            onChange={(e) => setUrlDraft(e.target.value)}
          />
          <Button type="button" variant="outline" onClick={handleApplyUrl}>
            {t("common.preview", { defaultValue: "Preview" })}
          </Button>
        </div>
      )}

      {description ? (
        <p className="text-xs text-muted-foreground">{description}</p>
      ) : null}

      {value ? (
        <div className="relative overflow-hidden rounded-xl border bg-muted/20">
          {!previewError ? (
            <img
              src={value}
              alt="Event cover preview"
              className="max-h-56 w-full object-cover"
              onError={() => setPreviewError(true)}
            />
          ) : (
            <div className="flex h-32 items-center justify-center text-xs text-destructive">
              Unable to load preview image from URL.
            </div>
          )}
        </div>
      ) : null}
    </div>
  )
}
