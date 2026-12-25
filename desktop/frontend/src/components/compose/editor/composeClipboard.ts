export function extractClipboardFiles(data: DataTransfer | null | undefined): {
  images: File[];
  attachments: File[];
} {
  const fromItems = Array.from(data?.items ?? [])
    .filter((it) => it.kind === "file")
    .map((it) => it.getAsFile())
    .filter((f): f is File => Boolean(f));
  const files =
    fromItems.length > 0 ? fromItems : Array.from(data?.files ?? []);
  const images: File[] = [];
  const attachments: File[] = [];
  for (const file of files) {
    if (
      file.type.startsWith("image/") ||
      /\.(png|jpe?g|gif|webp|bmp|avif)$/i.test(file.name)
    ) {
      images.push(file);
    } else {
      attachments.push(file);
    }
  }
  return { images, attachments };
}

export function extractClipboardImages(
  data: DataTransfer | null | undefined,
): File[] {
  return extractClipboardFiles(data).images;
}
