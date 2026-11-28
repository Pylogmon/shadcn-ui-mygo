import { parseDate } from "chrono-node/en";

globalThis.parseEnglishDate = (text, reference) => {
  const result = parseDate(text, new Date(reference));
  return result === null ? null : result.getTime();
};
