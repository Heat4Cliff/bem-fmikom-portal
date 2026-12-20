/** Make a web-sized copy after the server rejects an otherwise supported image's dimensions. */
export async function resizeUploadImage(file: File): Promise<File> {
  const extension = file.name.slice(file.name.lastIndexOf(".")).toLowerCase();
  const type = [".jpg", ".jpeg", ".jfif"].includes(extension)
    ? "image/jpeg"
    : extension === ".png"
      ? "image/png"
      : extension === ".webp"
        ? "image/webp"
        : null;
  if (!type)
    throw new Error("Ukuran gambar terlalu besar. Kurangi dimensinya atau gunakan JPG, PNG, atau WebP.");

  const url = URL.createObjectURL(file);
  try {
    const image = new Image();
    image.src = url;
    await image.decode();
    const { naturalWidth: width, naturalHeight: height } = image;
    if (!width || !height || width * height > 40_000_000) {
      throw new Error(
        "Resolusi gambar terlalu besar untuk diproses otomatis. Kurangi dimensinya terlebih dahulu.",
      );
    }
    const scale = Math.min(1, 4000 / width, 4000 / height, Math.sqrt(10_000_000 / (width * height)));
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.floor(width * scale));
    canvas.height = Math.max(1, Math.floor(height * scale));
    const context = canvas.getContext("2d");
    if (!context)
      throw new Error("Browser tidak dapat memproses gambar. Kurangi dimensinya terlebih dahulu.");
    context.drawImage(image, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, type, 0.88));
    if (!blob || blob.type !== type || blob.size > 5 * 1024 * 1024) {
      throw new Error(
        "Gambar belum dapat dioptimalkan di browser. Kurangi dimensi atau ukuran filenya terlebih dahulu.",
      );
    }
    return new File([blob], file.name, { type });
  } finally {
    URL.revokeObjectURL(url);
  }
}
