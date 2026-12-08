import eslint from '@antfu/eslint-config'
import solid from 'eslint-plugin-solid/configs/v2'

export default eslint(
  {
    typescript: true,
    formatters: true,
    ignores: [
      '**/dist/**',
      'sdks/js/browser/.size/**',
      '**/*.generated.ts',
      'ui/build/**',
      'ui/headless/**',
      'docs/**',
      'o11y_data/**',
    ],
  },
  {
    files: ['ui/src/**/*.{ts,tsx}', 'ui/tests/**/*.{ts,tsx}'],
    ...solid,
  },
)
