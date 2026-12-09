// ObjectURLs holds the blob: URLs a page makes, so whoever owns the store
// owns their lifetime: revoke one when its image goes, the rest when the
// page does.
export class ObjectURLs {
  private readonly urls = new Set<string>();

  create(blob: Blob): string {
    const url = URL.createObjectURL(blob);
    this.urls.add(url);
    return url;
  }

  revoke(url: string): void {
    if (this.urls.delete(url)) URL.revokeObjectURL(url);
  }

  revokeAll(): void {
    for (const url of this.urls) URL.revokeObjectURL(url);
    this.urls.clear();
  }
}
