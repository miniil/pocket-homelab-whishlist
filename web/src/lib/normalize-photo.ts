export async function normalizePhoto(
  file: File
): Promise<File> {
  const convert =
    ['image/avif', 'image/webp'].includes(file.type) ||
    /\.(avif|webp)$/i.test(file.name)

  if (!convert) return file

  const bitmap = await createImageBitmap(file)

  try {
    const canvas = document.createElement('canvas')

    const scale = Math.min(
      1,
      4096 / Math.max(bitmap.width, bitmap.height),
      Math.sqrt(16000000 / (bitmap.width * bitmap.height))
    )

    canvas.width = Math.max(
      1, Math.floor(bitmap.width * scale)
    )

    canvas.height = Math.max(
      1, Math.floor(bitmap.height * scale)
    )

    const ctx = canvas.getContext('2d')

    if (!ctx) {
      throw new Error('Image conversion unavailable')
    }

    ctx.fillStyle = '#ffffff'

    ctx.fillRect(
      0, 0, canvas.width, canvas.height
    )

    ctx.drawImage(
      bitmap,
      0, 0,
      canvas.width, canvas.height
    )

    const blob = await new Promise<Blob>(
      (resolve, reject) => {
        canvas.toBlob(
          result => {
            if (result) resolve(result)
            else reject(
              new Error('Image conversion failed')
            )
          },
          'image/jpeg',
          0.9
        )
      }
    )

    if (blob.type !== 'image/jpeg' ||
        blob.size > 8 * 1024 * 1024) {
      throw new Error('Converted image is too large or invalid')
    }

    return new File(
      [blob],
      file.name.replace(/\.[^.]+$/, '') + '.jpg',
      {
        type: 'image/jpeg',
        lastModified: Date.now()
      }
    )
  } finally {
    bitmap.close()
  }
}
