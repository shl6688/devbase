import { Badge } from "../../ui-lib/registry/components/badge";
import { Button, buttonVariants } from "../../ui-lib/registry/components/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "../../ui-lib/registry/components/card";
import {
  Dialog,
  DialogCloseButton,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "../../ui-lib/registry/components/dialog";
import { AuthPreview } from "./AuthPreview";

const items = [
  "button",
  "badge",
  "card",
  "dialog",
  "input",
  "field",
  "alert",
  "password-input",
  "auth-page",
  "login-form",
  "register-form",
];

export default function App() {
  return (
    <main className="mx-auto flex min-h-screen w-full max-w-4xl flex-col gap-8 px-6 py-12">
      <header className="space-y-3">
        <Badge tone="neutral">shadcn registry</Badge>
        <h1 className="text-3xl font-semibold tracking-tight">
          DevBase UI Library
        </h1>
        <p className="max-w-2xl text-sm leading-6 text-muted">
          组件源在 <code>registry/</code>，预览站单独构建；消费方按需复制源码。
          当前包含 {items.join("、")}。
        </p>
      </header>

      <section className="space-y-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-lg font-semibold tracking-tight">Auth</h2>
          <p className="text-sm text-muted">
            本地内存假数据；真实接入时把表单的 <code>onSubmit</code> 接到
            auth-demo 的 <code>/api/auth/*</code>。
          </p>
        </div>
        <AuthPreview />
      </section>

      <Card>
        <CardHeader>
          <CardTitle>Buttons</CardTitle>
          <CardDescription>Base UI + CVA + Tailwind tokens.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-3">
          <Button>Primary</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
          <Button size="sm">Small</Button>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Badges</CardTitle>
          <CardDescription>Status tones reuse the theme tokens.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-3">
          <Badge>Neutral</Badge>
          <Badge tone="success">Success</Badge>
          <Badge tone="warning">Warning</Badge>
          <Badge tone="danger">Danger</Badge>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Dialog</CardTitle>
          <CardDescription>
            Base UI handles focus trap, escape and outside press.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Dialog>
            <DialogTrigger
              className={buttonVariants({ variant: "secondary" })}
            >
              打开对话框
            </DialogTrigger>
            <DialogContent>
              <DialogTitle>DevBase UI Library</DialogTitle>
              <DialogDescription>
                这是一个由 Base UI Dialog 驱动的示例。安装到应用后，组件源码归应用所有。
              </DialogDescription>
              <div className="mt-6 flex justify-end">
                <DialogCloseButton>关闭</DialogCloseButton>
              </div>
            </DialogContent>
          </Dialog>
        </CardContent>
      </Card>
    </main>
  );
}
