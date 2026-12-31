// The set of books the signed-in user marked read — for the ✓ badge on book
// cards. Loaded at sign-in, refreshed while the page stays open (see
// refreshMarks.js), kept in sync by the "Read" toggle.
import { useSyncExternalStore } from "react";
import { fetchReadIds } from "./api/lists";

let ids = new Set();
let request = 0;
const listeners = new Set();

const set = (next) => {
  ids = next; // new identity so subscribers re-render
  listeners.forEach((l) => l());
};

export const loadReadBooks = () => {
  const mine = ++request;
  return fetchReadIds()
    .then((res) => {
      if (mine === request) set(new Set((res?.ids ?? []).map(Number)));
    })
    .catch(() => {}); // anonymous or offline: keep what we have
};

export const resetReadBooks = () => {
  request += 1;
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
