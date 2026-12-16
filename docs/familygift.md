# Family Gift integration - V1

This fork of Pocket Wishlist adds an optional integration with
Family Gift.

## Docker configuration

Configure the following environment variables:

| Variable | Description |
| --- | --- |
| FAMILYGIFT_ENCRYPTION_KEY | Persistent key used to encrypt Family Gift account credentials. |
| FAMILYGIFT_LOCAL_PHOTO_UPLOAD | Optional upload of locally stored gift photos to Family Gift. Default: false. |

Generate a new encryption key for a new installation:

    openssl rand -base64 32

Keep this key outside the Git repository.

Never publish your Family Gift refresh token, encryption key,
SQLite database or private environment configuration.

Keep the same encryption key when upgrading an existing database
containing connected Family Gift accounts.

## Connect your account

1. Sign in to Pocket Wishlist.
2. Open the Family Gift integration.
3. Connect using your Family Gift refresh token.
4. Choose the relevant groups and wishlist associations.
5. Configure synchronization for each wishlist.

Each Pocket user must connect their own Family Gift account.

An automatic login flow is not included in V1.

## Synchronization

The integration supports importing and exporting wishes,
bidirectional updates, group associations and deletion
synchronization when enabled.

Local changes can wake the synchronization worker immediately.
Remote changes are detected through periodic polling.

Enable the synchronization options appropriate for each wishlist.

Be particularly careful with deletion synchronization:
deleting a linked wish may also delete it in Family Gift,
and vice versa.

Conflicting changes are protected against automatic overwriting.
Some conflicts may require manual intervention.

## Product information

The optional Family Gift product lookup can complement Pocket's
native product metadata retrieval.

It can retrieve missing titles, prices and images for eligible
HTTPS product URLs.

Existing useful native metadata is preserved. Family Gift lookup
sends the product URL to the Family Gift service.

Always verify prices and currencies, especially on non-EUR shops.

## Photos

Remote image URLs can be synchronized.

Local photo upload is optional and requires:

    FAMILYGIFT_LOCAL_PHOTO_UPLOAD=true

Enabling this feature may transfer locally stored pictures
to the Family Gift service.

## Backup and upgrade

Before upgrading:

- Back up the entire persistent data directory.
- Keep the encryption key securely backed up separately.
- Stop the original instance before using its data with another
  container.
- Test migrations and synchronization using a separate instance.

To restore encrypted Family Gift accounts, the matching database
and encryption key are both required.

## V1 limitations

- Manual refresh token configuration.
- Remote changes use polling rather than real-time webhooks.
- Conflict resolution is not fully automated.
- Production multi-user validation remains necessary.
