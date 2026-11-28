import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

const project = process.argv[2];
if (!project) throw new Error("Pass the npm project with the fixed DayPicker dependencies");

const modules = resolve(project, "node_modules");
for (const [name, version] of Object.entries({
  "react-day-picker": "9.8.1", "date-fns": "4.1.0", "@date-fns/tz": "1.3.1",
})) {
  const metadata = JSON.parse(readFileSync(resolve(modules, name, "package.json"), "utf8"));
  if (metadata.version !== version) throw new Error(`Expected ${name}@${version}`);
}
const picker = resolve(modules, "react-day-picker/dist/esm");
const load = (file) => import(pathToFileURL(resolve(picker, file)).href);
const { DateLib } = await load("classes/DateLib.js");
const { getNavMonths } = await load("helpers/getNavMonth.js");
const { getNextFocus } = await load("helpers/getNextFocus.js");
const lib = new DateLib({ weekStartsOn: 1 });
const date = (text) => text && new Date(`${text}T00:00:00Z`);
const cases = [
  { name: "day after a disabled date", start: "2026-11-09", unit: "day", disabled: ["2026-11-10"] },
  { name: "weeks advance on the same weekday", start: "2026-11-09", unit: "week", disabled: ["2026-11-16"], hidden: ["2026-11-23"] },
  { name: "weeks retreat on the same weekday", start: "2026-11-30", unit: "week", before: true, hidden: ["2026-11-23", "2026-11-16"] },
  { name: "month advance keeps the clamped leap day", start: "2028-01-31", unit: "month", disabled: ["2028-02-29"] },
  { name: "month retreat keeps the clamped leap day", start: "2028-03-31", unit: "month", before: true, hidden: ["2028-02-29"] },
  { name: "years retry in the same month", start: "2028-02-29", unit: "year", disabled: ["2029-02-28"] },
  { name: "a week stops on the last navigable day", start: "2028-02-24", unit: "week", endMonth: "2028-02-01" },
  { name: "a month stops on the first navigable day", start: "2028-03-19", unit: "month", before: true, startMonth: "2028-03-25" },
  { name: "an unavailable upper bound leaves focus in place", start: "2028-02-24", unit: "week", endMonth: "2028-02-01", disabled: ["2028-02-29"] },
  { name: "unavailable start of the week", start: "2026-12-08", unit: "startOfWeek", before: true, disabled: ["2026-12-07"] },
  { name: "end of week stops at the end month", start: "2026-12-30", unit: "endOfWeek", endMonth: "2026-12-01" },
];

for (const c of cases) {
  const start = date(c.start);
  const [lo, hi] = getNavMonths({ startMonth: date(c.startMonth), endMonth: date(c.endMonth) }, lib);
  const props = { disabled: c.disabled?.map(date), hidden: c.hidden?.map(date) };
  const target = getNextFocus(c.unit, c.before ? "before" : "after", { date: start }, lo, hi, props, lib)?.date ?? start;
  c.result = target.toISOString().slice(0, 10);
}
process.stdout.write(`${JSON.stringify(cases, null, 2)}\n`);
