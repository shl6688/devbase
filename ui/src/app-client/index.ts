import type { ReactNode } from "react";

/**
 * Contract between the host application and a plugin's client entry.
 *
 * Plugins import these types with `import type` only: nothing here is emitted
 * at runtime, so a plugin chunk never depends on the host package.
 */
export interface ClientPluginContext {
  readonly app: {
    readonly name: string;
    readonly version: string;
  };
  readonly config: Readonly<Record<string, string>>;
  readonly services: {
    has(token: string): boolean;
    get<T>(token: string): T | undefined;
  };
  readonly slots: {
    /** Register a component in a named slot owned by the host. */
    register(id: string, render: () => ReactNode): void;
  };
  readonly headerActions: {
    register(id: string, action: ClientHeaderAction): void;
  };
  readonly i18n: {
    readonly locale: string;
    t(key: string, vars?: Record<string, string>): string;
  };
}

export interface ClientHeaderAction {
  readonly title: string;
  readonly order?: number;
  render(): ReactNode;
}

/** The default export of every plugin `client` entry. */
export interface ClientPlugin {
  readonly name: string;
  readonly version: string;
  setup(ctx: ClientPluginContext): void | Promise<void>;
}