import { Suspense } from "react";
import LoginForm from "../components/LoginForm";

export default function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ registered?: string }>;
}) {
  return (
    <Suspense fallback={<LoginForm showRegistrationSuccess={false} />}>
      <LoginPageContent searchParams={searchParams} />
    </Suspense>
  );
}

async function LoginPageContent({
  searchParams,
}: {
  searchParams: Promise<{ registered?: string }>;
}) {
  const params = await searchParams;
  return <LoginForm showRegistrationSuccess={params.registered === "1"} />;
}
