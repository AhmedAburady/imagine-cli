// The prerendered SPA shell carries the time the root route matched
// (`u:<ms>` in the dehydrated router state). The router matches again when
// the page loads, so the value means nothing at runtime; pinning it makes the
// build byte-for-byte reproducible, which lets CI check that the build the
// Go binary embeds (internal/webui/dist) is up to date.
const shell = new URL("../../internal/webui/dist/_shell.html", import.meta.url);
const html = await Bun.file(shell).text();
const pinned = html.replace(/(i:"__root__#",u:)\d+/g, "$10");
if (pinned === html) {
  throw new Error(
    `${shell.pathname}: no root match timestamp to pin; check the Start version`,
  );
}
await Bun.write(shell, pinned);
