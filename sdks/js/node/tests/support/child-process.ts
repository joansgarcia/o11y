import { execFile } from 'node:child_process'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const RESOLVE_CORE = fileURLToPath(
  new URL('./resolve-core.ts', import.meta.url),
)

export interface Exit {
  code: number | null
  stderr: string
}

export interface RunOptions {
  env: Record<string, string>
  nodeArgs?: string[]
}

export function runScript(
  script: string,
  { env, nodeArgs = [] }: RunOptions,
): Promise<Exit> {
  return new Promise((resolve) => {
    const child = execFile(
      process.execPath,
      [...nodeArgs, '--import', RESOLVE_CORE, script],
      {
        env: {
          ...process.env,
          ...env,
        },
      },
      (_err, _stdout, stderr) => resolve({ code: child.exitCode, stderr }),
    )
  })
}
