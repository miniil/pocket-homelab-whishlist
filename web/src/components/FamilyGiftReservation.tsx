import { useState } from 'react'
import { api, V1 } from '../lib/api'
import { Confirm, useToast } from './ui'
import { Icon } from './icons'

export type ReservationStatus = {
  state: string
  price_cents: number
}

type ReservationGift = {
  id: number
  name: string
  reservation?: ReservationStatus
}

export function FamilyGiftReservation({
  gift, ownerId, onRefresh
}: {
  gift: ReservationGift
  ownerId: number
  onRefresh: () => void
}) {
  const { toast } = useToast()

  const [status, setStatus] =
    useState(gift.reservation)

  const [busy, setBusy] = useState(false)
  const [uncertain, setUncertain] = useState(false)

  const [confirm, setConfirm] = useState<
    'reserve' | 'cancel' | null
  >(null)

  if (!status) return null

  const execute = async () => {
    if (!confirm || busy || uncertain) return

    const action = confirm

    setConfirm(null)
    setBusy(true)

    try {
      const result =
        await api.post<ReservationStatus>(
          `${V1}/familygift/users/${ownerId}/reservation-gifts`,
          {
            gift_id: gift.id,
            action,
            expected_price: status.price_cents
          }
        )

      setStatus(result)

      toast(
        action === 'reserve'
          ? 'Gift reserved'
          : 'Reservation cancelled'
      )
    } catch (e) {
      setUncertain(true)
      toast((e as Error).message, 'err')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="stack">

      {uncertain ? (
        <span className="badge warn">
          Refresh required
        </span>
      ) : status.state === 'mine' ? (
        <>
          <span className="badge ok">
            Reserved by you
          </span>

          <button type="button"
            className="btn sm"
            disabled={busy}
            onClick={() => setConfirm('cancel')}>
            Cancel reservation
          </button>
        </>
      ) : status.state === 'available' ? (
        <>
          <span className="badge ok">
            Available
          </span>

          <button type="button"
            className="btn primary sm"
            disabled={busy}
            onClick={() => setConfirm('reserve')}>
            <Icon name="gift" size={14} />
            Reserve
          </button>
        </>
      ) : status.state === 'taken' ? (
        <span className="badge warn">
          Already taken or partially reserved
        </span>
      ) : (
        <span className="muted small">
          Reservation unavailable
        </span>
      )}

      <button type="button"
        className="btn ghost sm"
        disabled={busy}
        onClick={onRefresh}>
        <Icon name="repeat" size={14} />
        Refresh status
      </button>

      {confirm && (
        <Confirm
          title={
            confirm === 'reserve'
              ? 'Reserve this gift?'
              : 'Cancel your reservation?'
          }
          message={
            confirm === 'reserve'
              ? 'Reserve ' + gift.name + ' for ' +
                (status.price_cents / 100)
                  .toFixed(2) + ' EUR?'
              : 'Release your reservation for ' +
                gift.name + '?'
          }
          danger={confirm === 'cancel'}
          confirmLabel={
            confirm === 'reserve'
              ? 'Reserve'
              : 'Cancel reservation'
          }
          onCancel={() => setConfirm(null)}
          onConfirm={execute}
        />
      )}
    </div>
  )
}
