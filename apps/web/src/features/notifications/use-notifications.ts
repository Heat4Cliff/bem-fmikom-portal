"use client";

import * as React from "react";
import { apiRequest } from "@/lib/api/client";

export type Notification = {
  kind: "aspiration" | "registration";
  id: number;
  form_id?: number;
  title: string;
  submitted_at: string;
};

const eventName = "bem-notifications-seen";
function storageKey(userId: number) {
  return `bem-notifications-seen-${userId}`;
}
function getSeen(userId: number) {
  try {
    return Number(localStorage.getItem(storageKey(userId))) || 0;
  } catch {
    return 0;
  }
}
export function markNotificationsSeen(userId: number, items: Notification[]) {
  const newest = Math.max(getSeen(userId), ...items.map((item) => Date.parse(item.submitted_at) || 0));
  try {
    localStorage.setItem(storageKey(userId), String(newest));
  } catch {
    return;
  }
  window.dispatchEvent(new Event(eventName));
}

export function useNotifications(userId: number | undefined) {
  const [items, setItems] = React.useState<Notification[]>([]);
  const [seen, setSeen] = React.useState(0);
  const [loading, setLoading] = React.useState(true);
  const [error, setError] = React.useState(false);
  React.useEffect(() => {
    if (!userId) {
      setLoading(false);
      return;
    }
    let active = true;
    const updateSeen = () => setSeen(getSeen(userId));
    const load = async () => {
      try {
        const result = await apiRequest<Notification[]>("/admin/notifications");
        if (active) {
          setItems(result);
          setError(false);
        }
      } catch {
        if (active) setError(true);
      } finally {
        if (active) setLoading(false);
      }
    };
    updateSeen();
    void load();
    const timer = window.setInterval(() => {
      if (!document.hidden) void load();
    }, 30000);
    const refresh = () => {
      if (!document.hidden) void load();
    };
    document.addEventListener("visibilitychange", refresh);
    window.addEventListener(eventName, updateSeen);
    window.addEventListener("storage", updateSeen);
    return () => {
      active = false;
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", refresh);
      window.removeEventListener(eventName, updateSeen);
      window.removeEventListener("storage", updateSeen);
    };
  }, [userId]);
  return {
    items,
    loading,
    error,
    unread: items.filter((item) => Date.parse(item.submitted_at) > seen).length,
  };
}
