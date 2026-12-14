import type { CapacitorConfig } from '@capacitor/cli'

const config: CapacitorConfig = {
  appId: 'eu.holo.area',
  appName: 'AREA',
  webDir: 'dist',
  android: {
    minWebViewVersion: 111,
  },
  server: {
    errorPath: 'startup-error.html',
  },
  plugins: {
    CapacitorHttp: {
      enabled: false,
    },
  },
}

export default config
