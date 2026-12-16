import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api, V1 } from '../lib/api'
import type { Wish } from '../lib/types'
import {
  Card, Confirm, Loading, useAsync, useToast
} from './ui'
import { Icon } from './icons'

type ExportStatus = {
  enabled: boolean
  connected: boolean
  linked: boolean
  pending: boolean
  can_export: boolean
  familygift_gift_id: number
  house_ids: number[]
}

export function FamilyGiftExport({
  wish
}: {
  wish: Wish
}) {
  const { toast } = useToast()
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState(false)

  const endpoint =
    `${V1}/familygift/export/${wish.id}`

  const { data, loading, error, reload } =
    useAsync(() =>
      api.get<ExportStatus>(endpoint),
      [wish.id, wish.list_id, wish.status, wish.updated_at]
    )

  const runExport = async () => {
    if (busy || loading || error || !data?.can_export) return

    setConfirm(false)
    setBusy(true)

    try {
      await api.post(endpoint, {
        confirm: true
      })

      toast('Gift exported to Family Gift')

    } catch (e) {
      toast((e as Error).message, 'err')
    } finally {
      await reload()
      setBusy(false)
    }
  }

  return (
    <Card title={
      <>
        <Icon name="gift" size={16} />
        Family Gift
      </>
    }>
      <div className="stack">

        {loading || busy ? (
          <Loading label={
            busy ? 'Exporting gift…' : 'Loading…'
          } />
        ) : error ? (
          <>
            <div className="callout warn">{error}</div>
            <button type="button" className="btn sm"
              onClick={() => reload()}>
              Refresh status
            </button>
          </>
        ) : !data?.enabled || !data.connected ? (
          <>
            <span className="muted small">
              Family Gift is not connected.
            </span>
            <Link to="/settings/apps">
              Connected apps
            </Link>
          </>
        ) : data.linked ? (
          <>
            <div className="row wrap">
              <span className="badge ok">
                <Icon name="check-circle" size={14} />
                Linked
              </span>

              {data.familygift_gift_id > 0 && (
                <span className="muted small">
                  Gift #{data.familygift_gift_id}
                </span>
              )}
            </div>

            {data.familygift_gift_id === 0 ? (
              <p className="muted small">
                This gift is linked to a different
                Family Gift account.
              </p>
            ) : (
              <p className="muted small">
                This gift already exists in Family Gift.
              </p>
            )}

            <Link to="/familygift">
              Open Family Gift
            </Link>
          </>
        ) : data.pending ? (
          <div className="callout warn">
            <Icon name="alert" size={16} />
            <span>
              Export pending. Check Family Gift before
              attempting another export.
            </span>
          </div>
        ) : data.house_ids.length === 0 ? (
          <>
            <p className="muted small">
              This wishlist is not associated with
              a Family Gift group.
            </p>
            <Link to={`/lists/${wish.list_id}`}>
              Configure wishlist
            </Link>
          </>
        ) : (
          <>
            <span className="badge">
              Not exported
            </span>

            <p className="muted small">
              {data.house_ids.length} associated group(s).
              Exporting will make this gift visible
              to their members.
            </p>

            {wish.price > 0 && wish.currency !== 'EUR' && (
              <p className="muted small">
                Only EUR prices are currently supported.
              </p>
            )}

            <div className="row wrap">
              <button
                type="button"
                className="btn primary"
                disabled={!data.can_export || busy}
                onClick={() => setConfirm(true)}
              >
                <Icon name="gift" size={15} />
                Export to Family Gift
              </button>
            </div>
          </>
        )}

        {!loading && !busy && data?.connected && (
          <button type="button"
            className="btn ghost sm"
            onClick={() => reload()}>
            <Icon name="refresh" size={14} />
            Refresh status
          </button>
        )}

      </div>

      {confirm && (
        <Confirm
          title="Export to Family Gift?"
          message={
            `Export "${wish.title}" to the ${
              data?.house_ids.length || 0
            } associated Family Gift group(s)?`
          }
          confirmLabel="Export gift"
          danger={false}
          onCancel={() => setConfirm(false)}
          onConfirm={runExport}
        />
      )}
    </Card>
  )
}
