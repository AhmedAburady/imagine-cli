// What the page loads once per round. Nothing here changes behind the
// page's back, so none of it refetches on focus: after Done the server is
// gone, and a refetch would only turn the result into an error. Nor is it
// kept once unused: a remounted editor loads the session as it is now.
export const once = {
  staleTime: Infinity,
  gcTime: 0,
  refetchOnWindowFocus: false,
} as const;
