import antfu from '@antfu/eslint-config'
import solid from 'eslint-plugin-solid/configs/v2'

export default antfu(
  {
    typescript: true,
    formatters: true,
    ignores: ['build/**', 'headless/**'],
  },
  {
    files: ['src/**/*.{ts,tsx}', 'tests/**/*.{ts,tsx}'],
    ...solid,
  },
)
