// The kinds of changes in the changelog, in the order they're summed up
export type ChangelogKind = "breaking" | "added" | "updated" | "fixed" | "removed" | "tweaks" | "other";

export const CHANGELOG_KINDS: { kind: Exclude<ChangelogKind, "other">; label: string }[] = [
  { kind: "breaking", label: "Breaking" },
  { kind: "added", label: "Added" },
  { kind: "updated", label: "Updated" },
  { kind: "fixed", label: "Fixed" },
  { kind: "removed", label: "Removed" },
  { kind: "tweaks", label: "UI Tweaks" },
];

export interface ChangelogGroup {
  kind: ChangelogKind;
  title: string; // The heading, like "Added"
  items: string[]; // Each change as markdown, with any lines under it
}

export interface ChangelogVersion {
  version: string; // Like 0.9.122
  date: string | null;
  groups: ChangelogGroup[];
}

const kindOf = (title: string): ChangelogKind => {
  if (/breaking/i.test(title)) return "breaking";
  if (/ui tweaks/i.test(title)) return "tweaks";
  if (/added/i.test(title)) return "added";
  if (/fixed/i.test(title)) return "fixed";
  if (/removed/i.test(title)) return "removed";
  if (/updated/i.test(title)) return "updated";
  return "other";
};

// parseChangelog splits CHANGELOG.md into versions, their groups of changes, and each change
export function parseChangelog(markdown: string): ChangelogVersion[] {
  const versions: ChangelogVersion[] = [];
  let version: ChangelogVersion | null = null;
  let group: ChangelogGroup | null = null;

  for (const line of markdown.split("\n")) {
    const heading = /^##\s*\[([^\]]+)\](?:\s*-\s*(\d{4}-\d{2}-\d{2}))?/.exec(line);
    if (heading) {
      version = { version: heading[1], date: heading[2] ?? null, groups: [] };
      versions.push(version);
      group = null;
      continue;
    }
    if (!version || /^-{3,}\s*$/.test(line)) continue;

    const groupHeading = /^###\s+(.+)$/.exec(line);
    if (groupHeading) {
      group = { kind: kindOf(groupHeading[1]), title: groupHeading[1].trim(), items: [] };
      version.groups.push(group);
      continue;
    }

    if (/^[-*]\s+/.test(line)) {
      if (!group) {
        group = { kind: "other", title: "", items: [] };
        version.groups.push(group);
      }
      group.items.push(line.replace(/^[-*]\s+/, ""));
    } else if (/^\s+\S/.test(line) && group && group.items.length > 0) {
      // A line under a change, like a nested list, stays with it
      group.items[group.items.length - 1] += "\n" + line.replace(/^ {2}/, "");
    } else if (line.trim() && group && group.items.length > 0) {
      group.items[group.items.length - 1] += "\n\n" + line;
    }
  }

  // Groups without changes say nothing
  for (const v of versions) v.groups = v.groups.filter((g) => g.items.length > 0);
  return versions;
}

export const normalizeVersion = (version: string) => version.trim().replace(/^v/, "").replace(/-.*$/, "");

// compareVersions is above 0 when a is newer than b
export function compareVersions(a: string, b: string): number {
  const parse = (v: string) =>
    normalizeVersion(v)
      .split(".")
      .map((n) => parseInt(n, 10) || 0);
  const [pa, pb] = [parse(a), parse(b)];
  for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
    const diff = (pa[i] ?? 0) - (pb[i] ?? 0);
    if (diff !== 0) return diff;
  }
  return 0;
}

// countKinds is how many changes of each kind a version has
export function countKinds(version: ChangelogVersion): Partial<Record<ChangelogKind, number>> {
  const counts: Partial<Record<ChangelogKind, number>> = {};
  for (const group of version.groups) counts[group.kind] = (counts[group.kind] ?? 0) + group.items.length;
  return counts;
}

// filterVersion keeps the changes with the text and of the kinds, all of a version when its number matches the text
export function filterVersion(version: ChangelogVersion, query: string, kinds: ChangelogKind[]): ChangelogVersion {
  const q = query.trim().toLowerCase();
  const versionMatches = !!q && version.version.toLowerCase().includes(q.replace(/^v/, ""));
  const groups = version.groups
    .filter((group) => kinds.length === 0 || kinds.includes(group.kind))
    .map((group) => ({
      ...group,
      items: !q || versionMatches ? group.items : group.items.filter((item) => item.toLowerCase().includes(q)),
    }))
    .filter((group) => group.items.length > 0);
  return { ...version, groups };
}
