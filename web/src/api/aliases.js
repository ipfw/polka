import { post } from "./lists";

// kind: "spelling" (books are listed together) | "pseudonym" (a link only)
export const addAuthorAlias = (authorId, name, kind) =>
  post(`admin/authors/${authorId}/aliases`, { name, kind });

export const deleteAuthorAlias = (id) => post(`admin/authors/aliases/${id}/delete`);
