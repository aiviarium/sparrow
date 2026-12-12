// The revision belongs to the bytes an editor loaded. A stat (or a read for
// comparison while a draft is dirty) must never rebase an unsaved change.
import { FilesError } from "./files";
import type { Mount } from "./mount";

type File = { authority: string; path: string };

export class Drafts {
  private readonly revisions = new Map<string, string>();

  forget(key: string) {
    this.revisions.delete(key);
  }

  // A rename keeps the file identity, even for files below a moved folder.
  rename(from: string, to: string) {
    for (const [key, revision] of [...this.revisions]) {
      if (key !== from && !key.startsWith(from + "/")) continue;
      this.forget(key);
      this.revisions.set(to + key.slice(from.length), revision);
    }
  }

  async read(key: string, mount: Mount, file: File, dirty: () => boolean) {
    const { authority, path } = file;
    const was = this.revisions.get(key);
    const protect = dirty();
    const { revision } = await mount.stat(authority, path);
    const data = await mount.read(authority, path);
    if (revision && revision !== (await mount.stat(authority, path)).revision) {
      throw new FilesError("other", "The file changed while it was being read. Open it again.");
    }
    if (!protect && !dirty() && this.revisions.get(key) === was) {
      if (revision) this.revisions.set(key, revision);
      else this.forget(key);
    }
    return data;
  }

  async write(key: string, mount: Mount, file: File, data: Uint8Array, o: { create: boolean; overwrite: boolean }, dirty = false) {
    const revision = o.overwrite ? this.revisions.get(key) : undefined;
    if (dirty && o.overwrite && !revision && (await mount.stat(file.authority, file.path)).revision) {
      throw new FilesError("other", "The draft's original revision is unknown. Use Save As to keep a copy before reopening the file.");
    }
    const stat = await mount.write(file.authority, file.path, data, { ...o, revision });
    if (stat.revision) this.revisions.set(key, stat.revision);
    else this.forget(key);
  }
}
