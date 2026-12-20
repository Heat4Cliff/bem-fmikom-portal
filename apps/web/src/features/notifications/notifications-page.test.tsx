import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { NotificationsPage } from "./notifications-page";

const { markSeen } = vi.hoisted(() => ({ markSeen: vi.fn() }));
vi.mock("@/lib/auth/auth-provider", () => ({ useAuth: () => ({ user: { id: 1 } }) }));
vi.mock("./use-notifications", () => ({
  markNotificationsSeen: markSeen,
  useNotifications: () => ({
    loading: false,
    error: false,
    items: [
      { kind: "aspiration", id: 2, title: "Aspirasi baru masuk", submitted_at: "2026-12-20T00:00:00Z" },
      {
        kind: "registration",
        id: 3,
        form_id: 4,
        title: "Pendaftaran BEM",
        submitted_at: "2026-12-20T00:00:00Z",
      },
    ],
  }),
}));
afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});
describe("notification list", () => {
  it("links received items to their scoped admin pages", () => {
    render(<NotificationsPage />);
    expect(screen.getByRole("link", { name: /Aspirasi baru masuk/ })).toHaveAttribute(
      "href",
      "/admin/aspirasi/2",
    );
    expect(screen.getByRole("link", { name: /Pendaftaran baru masuk/ })).toHaveAttribute(
      "href",
      "/admin/pendaftaran/4/submissions/3",
    );
    expect(markSeen).toHaveBeenCalled();
  });
});
