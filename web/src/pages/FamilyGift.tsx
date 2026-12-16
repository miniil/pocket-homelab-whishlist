import { useState } from 'react'
import { FamilyGiftSyncSettings } from '../components/FamilyGiftSyncSettings'
import {
  FamilyGiftReservation,
  type ReservationStatus
} from '../components/FamilyGiftReservation'
import { Link } from 'react-router-dom'
import { api, V1 } from '../lib/api'
import {
  Avatar, Card, Empty, Field, Loading,
  PageHeader, useAsync
} from '../components/ui'
import { Icon } from '../components/icons'
import type { List } from '../lib/types'
import { announceChange } from '../components/Layout'

type Member = {
  id: number
  username: string
}

type House = {
  id: number
  name: string
  users: Member[]
}

type Gift = {
  reservation?: ReservationStatus
  id: number
  name: string
  price: number
  photoUrl: string
  giftUrl: string
  giftComment: string
  rate: number | null
}

type Status = {
  enabled: boolean
  connected: boolean
  account?: {
    familygift_user_id: number
    username: string
  }
}

function safeURL(value: string): string {
  try {
    const url = new URL(value)
    return url.protocol === 'https:' ||
      url.protocol === 'http:' ? url.href : ''
  } catch {
    return ''
  }
}

export default function FamilyGift() {
  const { data, loading, error, reload } =
    useAsync(() =>
      api.get<Status>(`${V1}/familygift/status`)
    )

  return (
    <>
      <PageHeader
        title="Family Gift"
        sub="Browse your family groups and wishlists."
      />

      {loading ? <Loading /> : error ? (
        <Card>
          <p>{error}</p>
          <button className="btn sm" onClick={reload}>
            Retry
          </button>
        </Card>
      ) : !data?.enabled || !data.connected || !data.account ? (
        <Empty icon="gift" title="Family Gift is not connected">
          <Link to="/settings/apps">
            Configure Family Gift in Connected apps
          </Link>
        </Empty>
      ) : (
        <FamilyGroups
          key={data.account.familygift_user_id}
          ownID={data.account.familygift_user_id}
          username={data.account.username}
        />
      )}
    </>
  )
}

function FamilyGroups({
  ownID, username
}: {
  ownID: number
  username: string
}) {
  const { data, loading, error, reload } =
    useAsync(() =>
      api.get<House[]>(`${V1}/familygift/houses`)
    )

  const [houseID, setHouseID] = useState(0)
  const [memberID, setMemberID] = useState(ownID)

  const houses = data || []
  const selectedHouse = houses.find(h => h.id === houseID)

  const allMembers = Array.from(
    new Map(
      houses.flatMap(h => h.users)
        .map(u => [u.id, u])
    ).values()
  )

  const ownMember = allMembers.find(u => u.id === ownID) || {
    id: ownID,
    username: username || 'My wishlist'
  }

  const members = [
    ownMember,
    ...(selectedHouse ? selectedHouse.users : allMembers)
      .filter(u => u.id !== ownID)
  ]

  const selectedMember =
    members.find(u => u.id === memberID) || ownMember

  if (loading) return <Loading />

  if (error) return (
    <Card>
      <p>{error}</p>
      <button className="btn sm" onClick={reload}>
        Retry
      </button>
    </Card>
  )

  return (
    <>
      <h2 className="section-h">
        <Icon name="users" size={16} />
        My groups
      </h2>

      <Card className="mb">
        <Field label="Select a group">
          <select
            value={houseID}
            onChange={e => {
              setHouseID(Number(e.target.value))
              setMemberID(ownID)
            }}
          >
            <option value={0}>All groups</option>
            {houses.map(h => (
              <option key={h.id} value={h.id}>
                {h.name} ({h.users.length})
              </option>
            ))}
          </select>
        </Field>

        <div className="row wrap mt">
          <button className="btn sm" onClick={reload}>
            <Icon name="repeat" size={14} />
            Refresh groups
          </button>
        </div>
      </Card>

      <h2 className="section-h">
        <Icon name="user" size={16} />
        Members
      </h2>

      <Card className="mb">
        <div className="row wrap">
          {members.map(u => (
            <button
              type="button"
              key={u.id}
              className={`btn ${
                selectedMember.id === u.id ? 'primary' : ''
              }`}
              onClick={() => setMemberID(u.id)}
            >
              <Avatar name={u.username} size={24} />
              {u.username}
              {u.id === ownID ? ' (me)' : ''}
            </button>
          ))}
        </div>
      </Card>

      {selectedMember.id === ownID && (
        <>
      <FamilyGiftSyncSettings />
      <ImportFamilyGift />
    </>
      )}

      <MemberGifts
        key={selectedMember.id}
        member={selectedMember}
        isMine={selectedMember.id === ownID}
      />
    </>
  )
}


type ImportResult = {
  imported: number
  skipped: number
  invalid: number
}

function ImportFamilyGift() {
  const { data, loading, error } =
    useAsync(() =>
      api.get<List[]>(`${V1}/lists`)
    )

  const [listID, setListID] = useState('')
  const [currency, setCurrency] = useState('EUR')
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<ImportResult | null>(null)
  const [importError, setImportError] = useState('')

  const lists = (data || []).filter(
    l => l.kind === 'mine' && !l.archived
  )

  const selectedList = lists.find(
    l => String(l.id) === listID
  )

  const runImport = async () => {
    if (!selectedList || busy) return

    setBusy(true)
    setResult(null)
    setImportError('')

    try {
      const response = await api.post<ImportResult>(
        `${V1}/familygift/import`,
        {
          list_id: selectedList.id,
          currency: currency.trim().toUpperCase()
        }
      )

      setResult(response)
      announceChange()

    } catch (e) {
      setImportError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="Import to Pocket Wishlist" className="mb">
      <div className="stack">

        <p className="muted small">
          Import your Family Gift wishes into a Pocket wishlist.
          Previously imported gifts will not be duplicated.
        </p>

        {loading ? <Loading /> : error ? (
          <div className="callout warn">{error}</div>
        ) : lists.length === 0 ? (
          <p>Create a Pocket wishlist first.</p>
        ) : (
          <>
            <Field label="Destination wishlist">
              <select
                value={listID}
                disabled={busy}
                onChange={e => {
                  setListID(e.target.value)
                  setResult(null)
                  setImportError('')
                }}
              >
                <option value="">Select a wishlist</option>
                {lists.map(l => (
                  <option key={l.id} value={l.id}>
                    {l.name}
                  </option>
                ))}
              </select>
            </Field>

            <Field
              label="Currency"
              help="Currency of the prices in Family Gift."
            >
              <input
                value={currency}
                onChange={e => {
                  setCurrency(e.target.value.toUpperCase())
                  setResult(null)
                  setImportError('')
                }}
                maxLength={3}
                disabled={busy}
              />
            </Field>

            <div className="row wrap">
              <button
                type="button"
                className="btn primary"
                onClick={runImport}
                disabled={
                  busy ||
                  !selectedList ||
                  currency.trim().length !== 3
                }
              >
                <Icon name="download" size={16} />
                {busy ? 'Importing…' : 'Import gifts'}
              </button>
            </div>

            {busy && (
              <Loading label="Importing gifts and pictures…" />
            )}

            {importError && (
              <div className="callout warn">
                {importError}
              </div>
            )}

            {result && (
              <div className="stack">
                <div className="callout info">
                  <Icon name="check-circle" size={18} />
                  <div>
                    <b>Import completed</b>
                    <div>{result.imported} gifts imported</div>
                    <div>{result.skipped} already imported</div>
                    {result.invalid > 0 && (
                      <div>{result.invalid} invalid gifts</div>
                    )}
                  </div>
                </div>

                <Link
                  className="btn"
                  to={`/lists/${listID}`}
                >
                  Open Pocket wishlist
                </Link>
              </div>
            )}
          </>
        )}
      </div>
    </Card>
  )
}

function MemberGifts({
  member, isMine
}: {
  member: Member
  isMine: boolean
}) {
  const { data, loading, error, reload } =
    useAsync(() =>
      api.get<Gift[]>(
        `${V1}/familygift/users/${member.id}/${isMine ? 'gifts' : 'reservation-gifts'}`
      )
    )

  const gifts = data || []

  const price = (value: number) =>
    new Intl.NumberFormat(undefined, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2
    }).format(value)

  return (
    <>
      <div className="row wrap">
        <h2 className="section-h grow">
          <Icon name="gift" size={16} />
          {isMine ? 'My Family Gift wishlist' :
            `${member.username}'s wishlist`}
          {!loading && !error &&
            <span className="badge">{gifts.length}</span>}
        </h2>

        <button className="btn sm"
          onClick={reload} disabled={loading}>
          <Icon name="repeat" size={14} />
          Refresh gifts
        </button>
      </div>

      {loading ? <Loading /> : error ? (
        <Card><p>{error}</p></Card>
      ) : gifts.length === 0 ? (
        <Empty icon="gift" title="No gifts yet" />
      ) : (
        <div className="wish-grid mb">
          {gifts.map(gift => (
            <Card key={gift.id}>
              <div className="stack">
                {safeURL(gift.photoUrl) ? (
                  <img
                    src={safeURL(gift.photoUrl)}
                    alt=""
                    loading="lazy"
                    referrerPolicy="no-referrer"
                    style={{
                      width: '100%',
                      height: 170,
                      objectFit: 'contain',
                      borderRadius: 8
                    }}
                  />
                ) : (
                  <div style={{
                    height: 170,
                    display: 'grid',
                    placeItems: 'center'
                  }}>
                    <Icon name="gift" size={42} />
                  </div>
                )}

                <h3>{gift.name}</h3>

                {gift.price > 0 && (
                  <strong>{price(gift.price)}</strong>
                )}

                {gift.rate !== null && gift.rate > 0 && (
                  <span className="badge">
                    Priority: {gift.rate}
                  </span>
                )}

                {gift.giftComment && (
                  <p className="muted small"
                    style={{ whiteSpace: 'pre-wrap' }}>
                    {gift.giftComment}
                  </p>
                )}

                {safeURL(gift.giftUrl) && (
                  <a
                    className="btn sm"
                    href={safeURL(gift.giftUrl)}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    <Icon name="external" size={14} />
                    Open product
                  </a>
                )}

                {!isMine && (
                  <FamilyGiftReservation
                    gift={gift}
                    ownerId={member.id}
                    onRefresh={reload}
                  />
                )}
              </div>
            </Card>
          ))}
        </div>
      )}
    </>
  )
}
