"use client";

import { useEffect, useState } from "react";
import { formatActivityDateTime, formatFullDateTime } from "../data/dateTime";

interface ActivityDateProps {
  value: string | null | undefined;
  className?: string;
}

export default function ActivityDate({ value, className }: ActivityDateProps) {
  const [now, setNow] = useState<number | null>(null);

  useEffect(() => {
    setNow(Date.now());
  }, []);

  const formatted = now === null
    ? formatFullDateTime(value)
    : formatActivityDateTime(value, now);

  if (!formatted) return null;

  return (
    <time dateTime={value ?? undefined} className={className}>
      {formatted}
    </time>
  );
}
