// The set of books the signed-in user marked read — for the ✓ badge on book
// cards. Loaded at sign-in, refreshed while the page stays open (see
// refreshMarks.js), kept in sync by the "Read" toggle.
import { useSyncExternalStore } from "react";
import { fetchReadIds } from "./api/lists";

let ids = new Set();
let loaded = false; // marks are available: signed in and the list has arrived
let request = 0;
let session = 0;
const listeners = new Set();

const set = (next) => {
  ids = next; // new identity so subscribers re-render
  listeners.forEach((l) => l());
};

export const loadReadBooks = () => {
  const mine = ++request;
  const mySession = session;
  return fetchReadIds()
    .then((res) => {
      if (mySession !== session) return; // signed out meanwhile
      loaded = true;
      if (mine === request) set(new Set((res?.ids ?? []).map(Number)));
      else listeners.forEach((l) => l());
    })
    .catch(() => {}); // anonymous or offline: keep what we have
};

export const resetReadBooks = () => {
  request += 1;
  session += 1;
  loaded = false;
  set(new Set());
};

export const setBookRead = (bookId, read) => {
  const id = Number(bookId);
  if (read === ids.has(id)) return;
  request += 1; // a load already under way may not know about this change
  const next = new Set(ids);
  if (read) next.add(id);
  else next.delete(id);
  set(next);
};

const subscribe = (listener) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

export const useIsRead = (bookId) =>
  useSyncExternalStore(subscribe, () => ids.has(Number(bookId)), () => false);

// Whether book cards may offer the "Read" toggle.
export const useCanMarkRead = () => useSyncExternalStore(subscribe, () => loaded, () => false);
