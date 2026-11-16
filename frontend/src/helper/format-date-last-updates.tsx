import { makePlural } from "@/helper/make_plural";

export const formatLastUpdatedDate = (lastUpdateString: string, dateCreatedString: string) => {
  try {
    if (!lastUpdateString && !dateCreatedString) {
      return "Invalid Date";
    }
    let useDateString = lastUpdateString;
    if (lastUpdateString === "0001-01-01T00:00:00Z") {
      useDateString = dateCreatedString;
    }
    const date = new Date(useDateString);
    if (isNaN(date.getTime())) throw new Error();

    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));
    const diffWeeks = Math.floor(diffDays / 7);
    const diffMonths = Math.floor(diffDays / 30);
    const diffYears = Math.floor(diffDays / 365);

    if (diffYears >= 1) {
      return `Over ${diffYears} ${makePlural(diffYears, "year")} ago`;
    } else if (diffMonths >= 1) {
      return `${diffMonths} ${makePlural(diffMonths, "month")} ago`;
    } else if (diffWeeks >= 1) {
      return `${diffWeeks} ${makePlural(diffWeeks, "week")} ago`;
    } else if (diffDays >= 1) {
      return `${diffDays} ${makePlural(diffDays, "day")} ago`;
    } else {
      const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
      const diffMinutes = Math.floor(diffMs / (1000 * 60));
      if (diffHours >= 1) {
        return `${diffHours} ${makePlural(diffHours, "hour")} ago`;
      } else if (diffMinutes < 5) {
        return "Just a moment ago";
      } else {
        return `${diffMinutes} ${makePlural(diffMinutes, "minute")} ago`;
      }
    }
  } catch {
    return "Invalid Date";
  }
};

const TIME_ZONE_KEY = "aura-server-time-zone";

// isTimeZone reports whether the browser knows the time zone
const isTimeZone = (timeZone: string) => {
  try {
    new Intl.DateTimeFormat("en-US", { timeZone });
    return true;
  } catch {
    return false;
  }
};

// The last server time zone seen, so dates are right before the config status loads
let serverTimeZone: string | undefined = (() => {
  try {
    const saved = localStorage.getItem(TIME_ZONE_KEY);
    return saved && isTimeZone(saved) ? saved : undefined;
  } catch {
    return undefined;
  }
})();

// setServerTimeZone sets the time zone dates are shown in, the browser's when it's empty
export const setServerTimeZone = (timeZone: string | undefined) => {
  const next = timeZone && isTimeZone(timeZone) ? timeZone : undefined;
  if (next === serverTimeZone) return;
  serverTimeZone = next;
  try {
    if (next) localStorage.setItem(TIME_ZONE_KEY, next);
    else localStorage.removeItem(TIME_ZONE_KEY);
  } catch {
    // Without localStorage, it's set again when the config status loads
  }
};

// A date like 11/11/2026 at 1:00:07 PM in the server's time zone, empty when there's no date
export const formatDateAndTime = (value: string | number | Date | undefined | null) => {
  if (!value) return "";
  const date = new Date(value);
  if (isNaN(date.getTime()) || date.getTime() <= 0) return "";
  const day = date.toLocaleDateString("en-US", { timeZone: serverTimeZone });
  const time = date.toLocaleTimeString("en-US", {
    timeZone: serverTimeZone,
    hour: "numeric",
    minute: "2-digit",
    second: "2-digit",
    hour12: true,
  });
  return `${day} at ${time}`;
};

// A short time since the date, like "just now", "5m ago", "3h ago" or "2d ago"
export const formatTimeAgo = (value: string | number | Date, now = Date.now()) => {
  const seconds = Math.max(0, Math.round((now - new Date(value).getTime()) / 1000));
  if (seconds < 45) return "just now";
  if (seconds < 3600) return `${Math.max(1, Math.round(seconds / 60))}m ago`;
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
  return `${Math.floor(seconds / 86400)}d ago`;
};

// The day of a date in the server's time zone, like 11/15/2026
const serverDay = (date: Date) => date.toLocaleDateString("en-US", { timeZone: serverTimeZone });

// The hour a date is in, like "Today · 11 PM", "Yesterday · 3 PM" or "11/12/2026 · 9 AM", in the server's time zone
export const formatHourHeading = (value: string | number | Date, now = new Date()) => {
  const date = new Date(value);
  const hour = date.toLocaleTimeString("en-US", { timeZone: serverTimeZone, hour: "numeric", hour12: true });
  const day = serverDay(date);
  const yesterday = new Date(now.getTime() - 86_400_000);
  const dayLabel = day === serverDay(now) ? "Today" : day === serverDay(yesterday) ? "Yesterday" : day;
  return `${dayLabel} · ${hour}`;
};
