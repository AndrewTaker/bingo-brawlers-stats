import { cpSync, mkdirSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const src = resolve(root, 'node_modules/swagger-ui-dist')
const dest = resolve(root, 'public/swagger')

mkdirSync(dest, { recursive: true })
for (const file of ['swagger-ui.css', 'swagger-ui-bundle.js']) {
	cpSync(resolve(src, file), resolve(dest, file))
}
