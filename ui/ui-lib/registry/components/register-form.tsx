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

export interface RegisterFormValues {
  readonly username: string;
  readonly password: string;
}

export interface RegisterFormLabels {
  readonly username: string;
  readonly password: string;
  readonly confirmPassword: string;
  readonly submit: string;
  readonly submitting: string;
  readonly passwordMismatch: string;
}

const defaultLabels: RegisterFormLabels = {
  username: "用户名",
  password: "密码",
  confirmPassword: "确认密码",
  submit: "注册",
  submitting: "注册中…",
  passwordMismatch: "两次输入的密码不一致。",
};

export interface RegisterFormProps {
  readonly onSubmit: (values: RegisterFormValues) => void | Promise<void>;
  readonly submitting?: boolean;
  readonly error?: ReactNode;
  readonly fieldErrors?: Partial<
    Record<keyof RegisterFormValues | "confirmation", ReactNode>
  >;
  readonly labels?: Partial<RegisterFormLabels>;
  /** Rendered under the submit button, usually a line linking back to sign-in. */
  readonly footer?: ReactNode;
  readonly className?: string;
}

/** Create an account with a username and a password. */
export function RegisterForm({
  className,
  error,
  fieldErrors,
  footer,
  labels: labelOverrides,
  onSubmit,
  submitting = false,
}: RegisterFormProps) {
  const labels = { ...defaultLabels, ...labelOverrides };
  const id = useId();
  const ids = {
    username: `${id}-username`,
    password: `${id}-password`,
    confirmation: `${id}-confirmation`,
  };
  const [values, setValues] = useState({
    username: "",
    password: "",
    confirmation: "",
  });
  const [mismatch, setMismatch] = useState(false);
  const set =
    (field: keyof typeof values) =>
    (event: { target: { value: string } }) => {
      setValues((current) => ({ ...current, [field]: event.target.value }));
      if (mismatch) {
        setMismatch(false);
      }
    };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (values.password !== values.confirmation) {
      setMismatch(true);
      return;
    }
    setMismatch(false);
    await onSubmit({
      username: values.username.trim(),
      password: values.password,
    });
  };

  const confirmationError =
    fieldErrors?.confirmation ??
    (mismatch && values.password !== values.confirmation
      ? labels.passwordMismatch
      : undefined);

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
          <FieldLabel htmlFor={ids.username}>{labels.username}</FieldLabel>
          <Input
            aria-describedby={
              fieldErrors?.username ? `${ids.username}-error` : undefined
            }
            aria-invalid={fieldErrors?.username ? true : undefined}
            autoComplete="username"
            id={ids.username}
            name="username"
            onChange={set("username")}
            required
            value={values.username}
          />
          {fieldErrors?.username ? (
            <FieldError id={`${ids.username}-error`}>
              {fieldErrors.username}
            </FieldError>
          ) : null}
        </Field>

        <Field>
          <FieldLabel htmlFor={ids.password}>{labels.password}</FieldLabel>
          <Input
            aria-describedby={
              fieldErrors?.password ? `${ids.password}-error` : undefined
            }
            aria-invalid={fieldErrors?.password ? true : undefined}
            autoComplete="new-password"
            id={ids.password}
            name="password"
            onChange={set("password")}
            required
            type="password"
            value={values.password}
          />
          {fieldErrors?.password ? (
            <FieldError id={`${ids.password}-error`}>
              {fieldErrors.password}
            </FieldError>
          ) : null}
        </Field>

        <Field>
          <FieldLabel htmlFor={ids.confirmation}>
            {labels.confirmPassword}
          </FieldLabel>
          <Input
            aria-describedby={
              confirmationError ? `${ids.confirmation}-error` : undefined
            }
            aria-invalid={confirmationError ? true : undefined}
            autoComplete="new-password"
            id={ids.confirmation}
            name="confirmation"
            onChange={set("confirmation")}
            required
            type="password"
            value={values.confirmation}
          />
          {confirmationError ? (
            <FieldError id={`${ids.confirmation}-error`}>
              {confirmationError}
            </FieldError>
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
