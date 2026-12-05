"use client";

import { useEffect } from "react";

import { useRouter } from "next/navigation";

// Opens the Dashboard
export default function RootPage() {
  const router = useRouter();

  useEffect(() => {
    router.replace("/dashboard");
  }, [router]);

  return null;
}
