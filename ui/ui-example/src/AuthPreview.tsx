import { useState } from "react";

import { Alert, AlertDescription, AlertTitle } from "../../ui-lib/registry/components/alert";
import { AuthPage } from "../../ui-lib/registry/components/auth-page";
import { Button } from "../../ui-lib/registry/components/button";
import {
  LoginForm,
  type LoginFormValues,
} from "../../ui-lib/registry/components/login-form";
import {
  RegisterForm,
  type RegisterFormValues,
} from "../../ui-lib/registry/components/register-form";

type Mode = "login" | "register";
type FieldErrors = Partial<Record<"username" | "password", string>>;

interface Session {
  readonly username: string;
}

// Module-level so demo accounts survive mode switches. This preview is
// intentionally local: the registry forms only expose onSubmit, and a real
// host wires that callback to auth-demo's /api/auth/*.
const demoUsers = new Map<string, string>();

function validate(values: LoginFormValues): FieldErrors {
  const errors: FieldErrors = {};
  const username = values.username.trim();
  if (username.length < 3 || username.length > 32) {
    errors.username = "用户名长度需为 3–32 个字符";
  }
  if (values.password.length < 8 || values.password.length > 128) {
    errors.password = "密码长度需为 8–128 个字符";
  }
  return errors;
}

function wait(milliseconds: number): Promise<void> {
  return new Promise((resolve) => {
    setTimeout(resolve, milliseconds);
  });
}

/** Local preview of the auth components; it never calls the network. */
export function AuthPreview() {
  const [mode, setMode] = useState<Mode>("login");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [session, setSession] = useState<Session | null>(null);

  const switchMode = (next: Mode) => {
    setMode(next);
    setError(null);
    setFieldErrors({});
  };

  const handleLogin = async (values: LoginFormValues) => {
    setSubmitting(true);
    setError(null);
    setFieldErrors({});
    await wait(300);
    try {
      const errors = validate(values);
      if (Object.keys(errors).length > 0) {
        setFieldErrors(errors);
        return;
      }

      const username = values.username.trim();
      const password = demoUsers.get(username);
      if (password === undefined || password !== values.password) {
        setError("用户名或密码错误（本地演示）");
        return;
      }

      setSession({ username });
    } finally {
      setSubmitting(false);
    }
  };

  const handleRegister = async (values: RegisterFormValues) => {
    setSubmitting(true);
    setError(null);
    setFieldErrors({});
    await wait(300);
    try {
      const errors = validate(values);
      if (Object.keys(errors).length > 0) {
        setFieldErrors(errors);
        return;
      }

      const username = values.username.trim();
      if (demoUsers.has(username)) {
        setError("用户名已被注册（本地演示）");
        setFieldErrors({ username: "用户名已被注册" });
        return;
      }

      demoUsers.set(username, values.password);
      setSession({ username });
    } finally {
      setSubmitting(false);
    }
  };

  if (session) {
    return (
      <section className="overflow-hidden rounded-2xl border border-border">
        <AuthPage
          aside={<AuthAside />}
          asideLabel="认证说明"
          className="min-h-[42rem]"
          description={`当前用户：${session.username}`}
          logo={<BrandMark />}
          name="DevBase"
          title="已登录"
        >
          <div className="grid gap-4">
            <Alert role="status">
              <AlertTitle>认证成功</AlertTitle>
              <AlertDescription>
                这是本地内存演示；刷新页面后注册的账号和登录态都会丢失。
              </AlertDescription>
            </Alert>
            <Button
              onClick={() => {
                setSession(null);
                setMode("login");
              }}
              variant="secondary"
            >
              退出登录
            </Button>
          </div>
        </AuthPage>
      </section>
    );
  }

  return (
    <section className="overflow-hidden rounded-2xl border border-border">
      <AuthPage
        aside={<AuthAside />}
        asideLabel="认证说明"
        className="min-h-[42rem]"
        description={
          mode === "login"
            ? "用内存里的演示账号登录；这个预览不会发网络请求。"
            : "用户名 3–32 位，密码 8–128 位；注册后自动登录（仅内存）。"
        }
        logo={<BrandMark />}
        name="DevBase"
        title={mode === "login" ? "欢迎回来" : "创建账号"}
      >
        {mode === "login" ? (
          <LoginForm
            error={error}
            fieldErrors={fieldErrors}
            footer={
              <>
                还没有账号？{" "}
                <button
                  className="font-medium text-foreground underline-offset-4 hover:underline"
                  onClick={() => switchMode("register")}
                  type="button"
                >
                  注册
                </button>
              </>
            }
            onSubmit={handleLogin}
            submitting={submitting}
          />
        ) : (
          <RegisterForm
            error={error}
            fieldErrors={fieldErrors}
            footer={
              <>
                已有账号？{" "}
                <button
                  className="font-medium text-foreground underline-offset-4 hover:underline"
                  onClick={() => switchMode("login")}
                  type="button"
                >
                  登录
                </button>
              </>
            }
            onSubmit={handleRegister}
            submitting={submitting}
          />
        )}
      </AuthPage>
    </section>
  );
}

function BrandMark() {
  return (
    <span className="grid size-full place-items-center rounded-md bg-primary text-[11px] font-bold text-primary-foreground">
      DB
    </span>
  );
}

function AuthAside() {
  return (
    <div className="flex h-full flex-col justify-between gap-10 bg-primary p-10 text-primary-foreground xl:p-12">
      <div>
        <p className="text-xs font-semibold tracking-[0.16em] uppercase opacity-70">
          DevBase auth
        </p>
        <h2 className="mt-6 text-3xl leading-tight font-semibold tracking-tight">
          表单只收集，
          <br />
          契约负责约束。
        </h2>
        <p className="mt-6 max-w-sm text-sm leading-7 opacity-80">
          认证组件只负责表单与错误展示；真实接入时由消费方把 onSubmit 接到
          auth-demo 的 /api/auth/*。
        </p>
      </div>
      <ul className="space-y-3 border-t border-primary-foreground/15 pt-6 text-sm opacity-80">
        <li>POST /api/auth/register</li>
        <li>POST /api/auth/login</li>
        <li>GET /api/auth/me</li>
      </ul>
    </div>
  );
}
