// BlobImage shows a Blob as an <img>. Its object URL lives exactly as long
// as the element shows that blob: the ref callback creates it and its
// cleanup revokes it, so setup and cleanup mirror each other (safe under
// Strict Mode and <Activity>), and no URL outlives its image.
export function BlobImage({
  blob,
  ...props
}: Omit<React.ComponentProps<"img">, "src" | "ref"> & { blob?: Blob }) {
  return (
    <img
      {...props}
      alt={props.alt ?? ""}
      ref={(img) => {
        if (!img || !blob) return;
        const url = URL.createObjectURL(blob);
        img.src = url;
        return () => URL.revokeObjectURL(url);
      }}
    />
  );
}
