import { AuthForm } from "@/components/auth-form";

export default function AdminSignupPage() {
  return (
    <main className="auth-page">
      <AuthForm audience="admin" mode="signup" />
    </main>
  );
}
