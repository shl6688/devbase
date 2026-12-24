import {
  useId,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";

import { cn } from "@/lib/utils";
import { Alert, AlertDescription } from "./alert";
import { Button } from "./button";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "./field";
import { Input } from "./input";
import { PasswordInput } from "./password-input";

export interface LoginFormValues {
  readonly username: string;
  readonly password: string;
}

export interface LoginFormLabels {
  readonly username: string;
  readonly password: string;
  readonly submit: string;
  readonly submitting: string;
  readonly showPassword: string;
  readonly hidePassword: string;
}

const defaultLabels: LoginFormLabels = {
  username: "用户名",
  password: "密码",
  submit: "登录",
  submitting: "登录中…",
  showPassword: "显示密码",
  hidePassword: "隐藏密码",
};

export interface LoginFormProps {
  /** Called with the trimmed username and the password when the form is submitted. */
  readonly onSubmit: (values: LoginFormValues) => void | Promise<void>;
  /** Disables the submit button and shows `labels.submitting`. */
  readonly submitting?: boolean;
  /** A message about the whole attempt, such as wrong credentials. */
  readonly error?: ReactNode;
  readonly fieldErrors?: Partial<Record<keyof LoginFormValues, ReactNode>>;
  readonly labels?: Partial<LoginFormLabels>;
  /** Rendered under the password input, right-aligned. */
  readonly forgotPasswordLink?: ReactNode;
  /** Rendered under the submit button, usually a line linking to sign-up. */
  readonly footer?: ReactNode;
  readonly className?: string;
}

/** Sign in with a username and a password. */
export function LoginForm({
  className,
  error,
  fieldErrors,
  footer,
  forgotPasswordLink,
  labels: labelOverrides,
  onSubmit,
  submitting = false,
}: LoginFormProps) {
  const labels = { ...defaultLabels, ...labelOverrides };
  const id = useId();
  const usernameId = `${id}-username`;
  const passwordId = `${id}-password`;
  const usernameErrorId = `${usernameId}-error`;
  const passwordErrorId = `${passwordId}-error`;
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    await onSubmit({ username: username.trim(), password });
  };

  return (
    <form
      aria-busy={submitting}
      className={cn("grid gap-4", className)}
      onSubmit={handleSubmit}
    >
      {error ? (
        <Alert role="alert" variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : null}

      <FieldGroup>
        <Field>
          <FieldLabel htmlFor={usernameId}>{labels.username}</FieldLabel>
          <Input
            aria-describedby={fieldErrors?.username ? usernameErrorId : undefined}
            aria-invalid={fieldErrors?.username ? true : undefined}
            autoComplete="username"
            id={usernameId}
            name="username"
            onChange={(event) => setUsername(event.target.value)}
            required
            value={username}
          />
          {fieldErrors?.username ? (
            <FieldError id={usernameErrorId}>{fieldErrors.username}</FieldError>
          ) : null}
        </Field>

        <Field>
          <FieldLabel htmlFor={passwordId}>{labels.password}</FieldLabel>
          <PasswordInput
            aria-describedby={fieldErrors?.password ? passwordErrorId : undefined}
            aria-invalid={fieldErrors?.password ? true : undefined}
            autoComplete="current-password"
            hideLabel={labels.hidePassword}
            id={passwordId}
            name="password"
            onChange={(event) => setPassword(event.target.value)}
            required
            showLabel={labels.showPassword}
            value={password}
          />
          {fieldErrors?.password ? (
            <FieldError id={passwordErrorId}>{fieldErrors.password}</FieldError>
          ) : null}
          {forgotPasswordLink ? (
            <div className="flex justify-end text-sm text-muted [&_a]:underline-offset-4 [&_a:hover]:text-foreground [&_a:hover]:underline">
              {forgotPasswordLink}
            </div>
          ) : null}
        </Field>

        <Field>
          <Button className="w-full" disabled={submitting} type="submit">
            {submitting ? labels.submitting : labels.submit}
          </Button>
          {footer ? (
            <FieldDescription className="text-center">{footer}</FieldDescription>
          ) : null}
        </Field>
      </FieldGroup>
    </form>
  );
}
