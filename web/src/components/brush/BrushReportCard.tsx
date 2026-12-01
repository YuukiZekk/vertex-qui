/*
 * Copyright (c) 2026, vertex-qui contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api } from "@/lib/api"
import type { BrushReport } from "@/types/brush"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"
import { Field, SectionCard, ToggleRow } from "./section"

const PARTS = ["previous", "counts", "instances", "sites"] as const

// BrushReportCard sets when the daily upload report is sent and what it lists.
export function BrushReportCard() {
  const { t } = useTranslation("brush")
  const { data, error } = useQuery({ queryKey: ["brush", "report"], queryFn: () => api.getBrushReport() })

  return (
    <SectionCard title={t("report.title")} description={t("report.description")}>
      {data
        ? <ReportForm report={data} />
        : <p className="p-6 text-sm text-muted-foreground">{error ? t("report.loadFailed", { message: error.message }) : t("status.loading")}</p>}
    </SectionCard>
  )
}

function ReportForm({ report }: { report: BrushReport }) {
  const { t } = useTranslation("brush")
  const queryClient = useQueryClient()
  const [form, setForm] = useState({
    enabled: report.enabled,
    time: report.time,
    previous: report.previous,
    counts: report.counts,
    instances: report.instances,
    sites: report.sites,
  })
  const save = useMutation({
    mutationFn: () => api.setBrushReport(form),
    onSuccess: () => {
      toast.success(t("report.saved"))
      return queryClient.invalidateQueries({ queryKey: ["brush", "report"] })
    },
    onError: (err: Error) => toast.error(t("report.saveFailed"), { description: err.message }),
  })
  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    save.mutate()
  }
  const labels = {
    previous: t("report.previous"),
    counts: t("report.counts"),
    instances: t("report.instances"),
    sites: t("report.sites"),
  }

  return (
    <form onSubmit={onSubmit} className="space-y-4 p-6">
      <ToggleRow
        id="brush-report-enabled"
        label={t("report.enabled")}
        checked={form.enabled}
        onCheckedChange={(enabled) => setForm((prev) => ({ ...prev, enabled }))}
      />
      {form.enabled && !report.receiving && (
        <p className="text-sm text-amber-500">
          {t("report.noTarget")}{" "}
          <Link to="/settings" search={{ tab: "notifications" }} className="underline">{t("report.openNotifications")}</Link>
        </p>
      )}
      <Field id="brush-report-time" label={t("report.time")} help={t("report.timeHelp")}>
        <Input
          id="brush-report-time"
          type="time"
          required
          className="w-full sm:w-44"
          disabled={!form.enabled}
          value={form.time}
          onChange={(e) => setForm((prev) => ({ ...prev, time: e.target.value.slice(0, 5) }))}
        />
      </Field>
      <fieldset className="space-y-2">
        <legend className="mb-2 text-sm font-medium">{t("report.contents")}</legend>
        <div className="grid gap-3 sm:grid-cols-2">
          {PARTS.map((part) => (
            <div key={part} className="flex min-h-10 items-center gap-2">
              <Checkbox
                id={`brush-report-${part}`}
                disabled={!form.enabled}
                checked={form[part]}
                onCheckedChange={(checked) => setForm((prev) => ({ ...prev, [part]: checked === true }))}
              />
              <Label htmlFor={`brush-report-${part}`} className="flex-1 py-2 text-sm font-normal">{labels[part]}</Label>
            </div>
          ))}
        </div>
      </fieldset>
      <Button type="submit" className="w-full sm:w-auto" disabled={save.isPending || !form.time}>{t("actions.save")}</Button>
    </form>
  )
}
