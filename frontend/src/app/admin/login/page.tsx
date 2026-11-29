import { AuthForm } from "@/components/auth-form";

export default function AdminLoginPage() {
  return (
    <main className="auth-page">
      <AuthForm audience="admin" mode="login" />
    </main>
  );
}
