/** Image types accepted for uploads (cover photos). */
export const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'];
/** Largest file accepted before resizing. */
export const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

/** Why a file cannot be used, or null when it is fine. */
export const checkImage = (file: File) => {
  if (!IMAGE_TYPES.includes(file.type))
    return 'Chỉ nhận ảnh JPG, PNG hoặc WebP.';
  if (file.size > MAX_IMAGE_BYTES) return 'Ảnh lớn hơn 10 MB.';
  return null;
};

/**
 * Downscale in the browser before uploading (cover photos never need more
 * than ~1600 px wide), re-encoded as JPEG. Smaller uploads, no EXIF.
 */
export const resizeImage = async (
  file: File,
  maxWidth = 1600,
  quality = 0.85
): Promise<File> => {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, maxWidth / bitmap.width);
  const canvas = document.createElement('canvas');
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  canvas.getContext('2d')!.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  const blob = await new Promise<Blob>((resolve, reject) =>
    canvas.toBlob(
      b => (b ? resolve(b) : reject(new Error('encode'))),
      'image/jpeg',
      quality
    )
  );
  return new File([blob], file.name.replace(/\.\w+$/, '') + '.jpg', {
    type: 'image/jpeg',
  });
};
