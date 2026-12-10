import { createRoot } from "react-dom/client";
import { RouterProvider, createBrowserRouter } from "react-router";

import { routes } from "@/vite/routes";
import { rememberScroll } from "@/vite/scroll-memory";

import "../app/globals.css";
import "./fonts.css";

// The web UI, served by aura with the API
const router = createBrowserRouter(routes);
rememberScroll(router);

const root = document.getElementById("root");
if (root) {
  createRoot(root).render(<RouterProvider router={router} />);
}
