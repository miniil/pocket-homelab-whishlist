import { useState } from 'react'
import { api, V1 } from '../lib/api'
import {
  Card, Loading, Switch, SettingRow,
  useAsync, useToast
} from './ui'
import { Icon } from './icons'

type SyncOptions = {
  auto_export: boolean
  auto_import: boolean
  auto_update: boolean
  auto_delete: boolean
  interval_seconds: number
}

type SyncView = {
  available: boolean
  list_id: number
  list_name: string
  after_id: number
  options: SyncOptions
}

const endpoint =
  `${V1}/familygift/sync-settings`

export function FamilyGiftSyncSettings() {
  const { data, loading, error, reload } =
    useAsync(() =>
      api.get<SyncView[]>(endpoint)
    )

  if (loading) return <Loading />

  if (error) return (
    <Card title="Synchronization settings">
      <div className="callout warn">
        {error}
      </div>
      <button className="btn sm"
        onClick={reload}>
        Retry
      </button>
    </Card>
  )

  if (!data?.length) return null

  return (
    <>
      {data.map(view => (
        <SyncForm
          key={view.list_id}
          view={view}
        />
      ))}
    </>
  )
}

function SyncForm({
  view
}: {
  view: SyncView
}) {
  const { toast } = useToast()

  const [options, setOptions] =
    useState(view.options)

  const [saved, setSaved] =
    useState(view.options)

  const [busy, setBusy] = useState(false)

  const [includeExisting, setIncludeExisting] =
    useState(false)

  const [afterID, setAfterID] =
    useState(view.after_id)

  const dirty =
    JSON.stringify(options) !==
    JSON.stringify(saved) ||
    (options.auto_export && includeExisting)

  const enabled =
    saved.auto_export ||
    saved.auto_import ||
    saved.auto_update ||
    saved.auto_delete

  const toggle = (
    field: keyof Omit<SyncOptions,
      'interval_seconds'>,
    value: boolean
  ) => {
    setOptions(old => {
      const next = {
        ...old,
        [field]: value
      }

      if (!next.auto_update) {
        next.auto_delete = false
      }

      return next
    })
  }

  const save = async () => {
    if (busy) return

    setBusy(true)

    try {
      const result =
        await api.put<SyncView>(
          endpoint, {
          list_id: view.list_id,
          options,
          include_existing:
            options.auto_export && includeExisting
        })

      setSaved(result.options)
      setOptions(result.options)
      setAfterID(result.after_id)
      setIncludeExisting(false)

      toast('Synchronization settings saved')
    } catch (e) {
      toast((e as Error).message, 'err')
    } finally {
      setBusy(false)
    }
  }

  const synchronize = async () => {
    if (busy || dirty || !enabled) return

    setBusy(true)

    try {
      await api.post(endpoint, {
        list_id: view.list_id
      })

      toast('Synchronization requested')
    } catch (e) {
      toast((e as Error).message, 'err')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="Synchronization settings"
      sub={view.list_name}
      className="mb"
    >
      <div className="stack">

        <SettingRow
          title="Automatic export"
          help="Send new Pocket wishes to Family Gift."
        >
          <Switch
            checked={options.auto_export}
            disabled={busy}
            onChange={v => toggle(
              'auto_export', v
            )}
          />
        </SettingRow>

        <SettingRow
          title="Automatic import"
          help="Import new gifts from linked groups."
        >
          <Switch
            checked={options.auto_import}
            disabled={busy}
            onChange={v => toggle(
              'auto_import', v
            )}
          />
        </SettingRow>

        <SettingRow
          title="Synchronize modifications"
          help="Synchronize supported gift fields in both directions."
        >
          <Switch
            checked={options.auto_update}
            disabled={busy}
            onChange={v => toggle(
              'auto_update', v
            )}
          />
        </SettingRow>

        <SettingRow
          title="Synchronize deletions"
          help="Deleting a linked gift may also delete it in the other application."
        >
          <Switch
            checked={options.auto_delete}
            disabled={busy || !options.auto_update}
            onChange={v => toggle(
              'auto_delete', v
            )}
          />
        </SettingRow>

        <SettingRow
          title="Export existing wishes"
          help="Also export older eligible wishes that have not yet been linked."
        >
          <Switch
            checked={includeExisting && options.auto_export}
            disabled={busy || !options.auto_export}
            onChange={setIncludeExisting}
          />
        </SettingRow>

        <SettingRow
          title="Synchronization interval"
          help="Check Family Gift for remote changes."
        >
          <select
            value={options.interval_seconds}
            disabled={busy}
            onChange={e => setOptions(old => ({
              ...old,
              interval_seconds:
                Number(e.target.value)
            }))}
          >
            <option value={15}>15 seconds</option>
            <option value={30}>30 seconds</option>
            <option value={60}>1 minute</option>
            <option value={120}>2 minutes</option>
            <option value={300}>5 minutes</option>
          </select>
        </SettingRow>

        <p className="muted small">
          {afterID === 0
            ? 'All eligible unlinked wishes may be exported.'
            : 'Automatic export applies to eligible new wishes.'}
        </p>

        {options.auto_delete && (
          <div className="callout warn">
            <Icon name="alert" size={16} />
            <span>
              Linked gifts may be deleted in both
              applications. Conflicts remain blocked.
            </span>
          </div>
        )}

        <div className="row wrap">
          <button
            type="button"
            className="btn primary"
            disabled={busy || !dirty}
            onClick={save}
          >
            Save settings
          </button>

          <button
            type="button"
            className="btn"
            disabled={busy || dirty || !enabled}
            onClick={synchronize}
          >
            <Icon name="repeat" size={14} />
            Synchronize now
          </button>
        </div>

      </div>
    </Card>
  )
}
