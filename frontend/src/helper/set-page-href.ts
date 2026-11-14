// setPageHref is the link to a set's page, with what the page needs to get the set from MediUX
export const setPageHref = (set: {
  id: string;
  type?: string; // show, movie or collection, the library's type finds it when it's empty
  libraryTitle?: string;
  tmdbID?: string; // The item's, needed for collection sets
  edition?: string;
}) => {
  const params = new URLSearchParams();
  if (set.type) params.set("type", set.type);
  if (set.libraryTitle) params.set("library", set.libraryTitle);
  if (set.tmdbID) params.set("tmdb_id", set.tmdbID);
  if (set.edition) params.set("edition", set.edition);
  const query = params.toString();
  return `/sets/${encodeURIComponent(set.id)}${query ? `?${query}` : ""}`;
};
