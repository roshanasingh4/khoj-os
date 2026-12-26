// Where My Documents lives.
//  1. The app's own server (khoj-lifeskills): ~/Documents/My Documents (in lab mode ~/My work/My Documents), through
//     /api/docs/v1/ (docs/contracts.md).
//  2. If that cannot be reached: a folder the student picks (File System Access API), for this visit only.
//  3. Otherwise: each saved file is downloaded.
import { looksLikeID } from './ui.js';

export const FOLDERS = ['marksheets', 'certificates', 'photos', 'other'];
const API = 'api/docs/v1/';

let mode = null; // 'server' | 'folder' | 'download'
let dirHandle = null;

export class DocsError extends Error {
  constructor(code) { super(code); this.code = code; }
}

export function checkName(name) {
  if (!/^[A-Za-z0-9][A-Za-z0-9 _.()-]{0,78}\.(jpg|jpeg|png|pdf)$/.test(name) || name.includes('..')) return 'bad_name';
  if (looksLikeID(name)) return 'id_number';
  return '';
}

export async function detect() {
  if (mode === 'server' || mode === 'folder') return mode;
  try {
    const r = await fetch(`${API}files`, { cache: 'no-store' });
    if (r.ok && (r.headers.get('content-type') || '').includes('json')) { mode = 'server'; return mode; }
  } catch { /* not reachable */ }
  mode = 'showDirectoryPicker' in window ? 'picker' : 'download';
  return mode;
}
export const getMode = () => mode;

/** Only for mode 'picker': ask the student to choose a folder. */
export async function chooseFolder() {
  dirHandle = await window.showDirectoryPicker({ id: 'khoj-my-documents', mode: 'readwrite', startIn: 'documents' });
  for (const f of FOLDERS) await dirHandle.getDirectoryHandle(f, { create: true });
  mode = 'folder';
}

export async function list() {
  await detect();
  if (mode === 'server') {
    const r = await fetch(`${API}files`, { cache: 'no-store' });
    if (!r.ok) throw new DocsError('unavailable');
    return r.json();
  }
  if (mode === 'folder') {
    const files = [];
    for (const folder of FOLDERS) {
      const d = await dirHandle.getDirectoryHandle(folder, { create: true });
      for await (const [name, hd] of d.entries()) {
        if (hd.kind !== 'file' || checkName(name)) continue;
        const f = await hd.getFile();
        files.push({ folder, name, size: f.size, modified: new Date(f.lastModified).toISOString(), type: f.type });
      }
    }
    files.sort((a, b) => b.modified.localeCompare(a.modified));
    return { location: dirHandle.name, folders: FOLDERS, files, used: files.reduce((s, f) => s + f.size, 0), quota: 0 };
  }
  return { location: null, folders: FOLDERS, files: [], used: 0, quota: 0 };
}

async function errorOf(r) {
  const j = await r.json().catch(() => ({}));
  return new DocsError(j.error || 'failed');
}

/** Save a blob. Throws DocsError('exists') unless replace is true. Returns the mode used. */
export async function save(folder, name, blob, { replace = false } = {}) {
  const bad = checkName(name);
  if (bad) throw new DocsError(bad);
  await detect();
  if (mode === 'server') {
    const r = await fetch(`${API}files/${folder}/${encodeURIComponent(name)}${replace ? '?replace=1' : ''}`, {
      method: 'PUT', body: blob, headers: { 'Content-Type': blob.type || 'application/octet-stream' },
    });
    if (!r.ok) throw await errorOf(r);
    return mode;
  }
  if (mode === 'folder') {
    const d = await dirHandle.getDirectoryHandle(folder, { create: true });
    if (!replace) {
      try { await d.getFileHandle(name); throw new DocsError('exists'); } catch (e) { if (e instanceof DocsError) throw e; }
    }
    const fh = await d.getFileHandle(name, { create: true });
    const w = await fh.createWritable();
    await w.write(blob);
    await w.close();
    return mode;
  }
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  return 'download';
}

export async function read(folder, name) {
  if (mode === 'server') {
    const r = await fetch(`${API}files/${folder}/${encodeURIComponent(name)}`, { cache: 'no-store' });
    if (!r.ok) throw await errorOf(r);
    return r.blob();
  }
  const d = await dirHandle.getDirectoryHandle(folder);
  return (await d.getFileHandle(name)).getFile();
}

// In a chosen folder there is no trash: a deleted file is kept in memory for a minute, so restore() can write it back.
const undoable = new Map();

/** Delete a document. The server moves it to a hidden trash; restore() brings it back. */
export async function remove(folder, name, { undo = true } = {}) {
  if (mode === 'server') {
    const r = await fetch(`${API}files/${folder}/${encodeURIComponent(name)}`, { method: 'DELETE' });
    if (!r.ok && r.status !== 404) throw await errorOf(r);
    return;
  }
  const d = await dirHandle.getDirectoryHandle(folder);
  const key = `${folder}/${name}`;
  if (undo) {
    undoable.set(key, await (await d.getFileHandle(name)).getFile());
    setTimeout(() => undoable.delete(key), 60000);
  }
  await d.removeEntry(name);
}

/** Bring back a document deleted a moment ago. Throws DocsError('not_found') when it is gone for good. */
export async function restore(folder, name) {
  if (mode === 'server') {
    const r = await fetch(`${API}restore`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ folder, name }),
    });
    if (!r.ok) throw await errorOf(r);
    return;
  }
  const key = `${folder}/${name}`;
  const blob = undoable.get(key);
  if (!blob) throw new DocsError('not_found');
  await save(folder, name, blob);
  undoable.delete(key);
}

export async function rename(folder, name, toFolder, toName) {
  const bad = checkName(toName);
  if (bad) throw new DocsError(bad);
  if (mode === 'server') {
    const r = await fetch(`${API}rename`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ folder, name, to_folder: toFolder, to_name: toName }),
    });
    if (!r.ok) throw await errorOf(r);
    return;
  }
  const blob = await read(folder, name);
  await save(toFolder, toName, blob);
  await remove(folder, name, { undo: false });
}
