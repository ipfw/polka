// The signed-in user's tags and the books carrying them — for book cards,
// the book page and the tags page. Loaded once per sign-in, reloaded after
// every change.
import { useSyncExternalStore } from "react";
import { fetchTags } from "./api/tags";

const EMPTY = { loaded: false, tags: [], byId: new Map(), books: {} };

let state = EMPTY;
let request = 0;
const listeners = new Set();

const set = (next) => {
  state = next;
  listeners.forEach((l) => l());
};

export const loadTags = () => {
  const mine = ++request;
  return fetchTags()
    .then((res) => {
      if (mine !== request) return; // a newer load or a sign-out won
      const tags = res?.tags ?? [];
      set({ loaded: true, tags, byId: new Map(tags.map((tag) => [tag.id, tag])), books: res?.books ?? {} });
    })
    .catch(() => {}); // offline: cards simply show no tags
};

export const resetTags = () => {
  request += 1;
  set(EMPTY);
};

const subscribe = (listener) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

export const useTags = () => useSyncExternalStore(subscribe, () => state, () => EMPTY);

export const useBookTags = (bookId) => {
  const { byId, books } = useTags();
  return (books[bookId] ?? []).map((id) => byId.get(id)).filter(Boolean);
};
