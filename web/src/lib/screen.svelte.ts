// A phone cannot show the table: held either way it is too small to read.
const query = matchMedia("(max-width: 700px), (max-height: 480px)");
export const screenSize = $state({ small: query.matches });
query.addEventListener("change", (e) => (screenSize.small = e.matches));
