import api from "./api";
import { post } from "./lists";

// { tags: [{ id, name, books }], books: { [bookId]: [tagId, …] } }
export const fetchTags = () => api.getJson("api/v1/tags");

export const fetchTagBooks = (ids, offset = 0) =>
  api.getJson(`api/v1/tags/books?ids=${ids.join(",")}&offset=${offset}`);

export const tagBook = (bookId, name) => post(`api/v1/books/${bookId}/tags`, { name });

export const untagBook = (bookId, tagId) => post(`api/v1/books/${bookId}/tags/remove`, { tagId });

export const renameTag = (id, name) => post(`api/v1/tags/${id}`, { name });

export const deleteTag = (id) => post(`api/v1/tags/${id}/delete`);
