// The page may stay open for days while books get marked and tagged elsewhere
// (another device, a reader app, an import), so the ✓ badges and tags are
// reloaded when the user moves to another page or returns to the tab.
import { useEffect } from "react";
import { useLocation } from "react-router-dom";
import { loadReadBooks } from "./readBooks";
import { loadTags } from "./bookTags";

const MIN_INTERVAL = 15_000;
let last = 0;

export const loadMarks = () => {
  last = Date.now();
  loadReadBooks();
  loadTags();
};

const refresh = () => {
  if (!document.hidden && Date.now() - last >= MIN_INTERVAL) loadMarks();
};

// Rendered inside the router while a user is signed in.
export const MarksRefresher = () => {
  const { key } = useLocation();
  useEffect(refresh, [key]);
  useEffect(() => {
    document.addEventListener("visibilitychange", refresh);
    return () => document.removeEventListener("visibilitychange", refresh);
  }, []);
  return null;
};
