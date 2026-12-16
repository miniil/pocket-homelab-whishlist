import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api, V1 } from '../lib/api'
import type { List } from '../lib/types'
import {
  Modal, Loading, useAsync, useToast
} from './ui'

type House = {
  id: number
  name: string
  users: { id: number; username: string }[]
}

type ListLink = {
  list_id: number
  familygift_house_id: number
}

type Status = {
  enabled: boolean
  connected: boolean
}

export function FamilyGiftListModal({
  list, onClose, onSaved
}: {
  list: List
  onClose: () => void
  onSaved: () => void
}) {
  const { toast } = useToast()
  const [selected, setSelected] =
    useState<number[] | null>(null)
  const [busy, setBusy] = useState(false)

  const { data, loading, error, reload } =
    useAsync(async () => {
      const status = await api.get<Status>(
        `${V1}/familygift/status`
      )

      if (!status.enabled || !status.connected) {
        return {
          status,
          houses: [] as House[],
          links: [] as ListLink[]
        }
      }

      const [houses, links] = await Promise.all([
        api.get<House[]>(`${V1}/familygift/houses`),
        api.get<ListLink[]>(`${V1}/familygift/list-links`)
      ])

      return { status, houses, links }
    }, [list.id])

  const initial = (data?.links || [])
    .filter(l => l.list_id === list.id)
    .map(l => l.familygift_house_id)

  const checked = selected ?? initial

  const toggle = (id: number) => {
    setSelected(
      checked.includes(id)
        ? checked.filter(x => x !== id)
        : [...checked, id]
    )
  }

  const unavailable = checked.filter(
    id => !data?.houses.some(h => h.id === id)
  )

  const save = async () => {
    if (busy || loading || error || !data?.status.connected ||
        !data.status.enabled || unavailable.length > 0) return

    setBusy(true)

    try {
      await api.put<ListLink[]>(
        `${V1}/familygift/list-links/${list.id}`,
        { house_ids: checked }
      )

      toast('Family Gift associations saved')
      onSaved()
    } catch (e) {
      toast((e as Error).message, 'err')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Family Gift synchronization"
      onClose={() => {
        if (!busy) onClose()
      }}
    >
      <div className="stack loose">
        <h3>{list.name}</h3>

        <p className="muted small">
          Select the Family Gift groups associated
          with this Pocket wishlist.
        </p>

        {loading ? <Loading /> : error ? (
          <div className="stack">
            <div className="callout warn">{error}</div>
            <button type="button" className="btn"
              onClick={() => reload()}>
              Retry
            </button>
          </div>
        ) : !data?.status.enabled ||
            !data.status.connected ? (
          <div className="callout info">
            Family Gift is not connected.
            <Link to="/settings/apps">
              Open Connected apps
            </Link>
          </div>
        ) : (
          <>
            {data.houses.length === 0 && (
              <p>No Family Gift groups available.</p>
            )}

            {data.houses.map(house => {
              const otherList = data.links.find(
                l => l.familygift_house_id === house.id &&
                     l.list_id !== list.id
              )

              return (
                <label key={house.id} className="check-row">
                  <input
                    type="checkbox"
                    checked={checked.includes(house.id)}
                    disabled={busy || !!otherList}
                    onChange={() => toggle(house.id)}
                  />

                  <span>
                    <b>{house.name}</b>
                    <div className="muted small">
                      {house.users.length} members
                    </div>

                    {otherList && (
                      <div className="muted small">
                        Already associated with another wishlist
                      </div>
                    )}
                  </span>
                </label>
              )
            })}

            {unavailable.map(id => (
              <label key={id} className="check-row">
                <input type="checkbox"
                  checked
                  disabled={busy}
                  onChange={() => toggle(id)}
                />
                <span>
                  Unavailable group #{id}
                  <div className="muted small">
                    Uncheck to remove this association.
                  </div>
                </span>
              </label>
            ))}

            <div className="callout info">
              {checked.length} group(s) selected.
              Saving associations does not modify
              your Family Gift gifts yet.
            </div>

            <div className="form-actions">
              <button type="button" className="btn"
                onClick={onClose} disabled={busy}>
                Cancel
              </button>

              <button type="button"
                className="btn primary"
                onClick={save}
                disabled={busy || unavailable.length > 0}>
                {busy ? 'Saving…' : 'Save associations'}
              </button>
            </div>
          </>
        )}
      </div>
    </Modal>
  )
}
