module.exports = {
  hostRules: [
    {
      hostType: 'npm',
      matchHost: 'pkgs.dev.azure.com',
      username: 'apikey',
      password: process.env.RENOVATE_TOKEN,
    },
  ],
  platform: "azure",
  onboarding: true,
  endpoint: "https://dev.azure.com/ThijmenBrand/",
  token: "${RENOVATE_TOKEN}",
  "repositories": ["S-A-RB01-CMK Application Profiler/Application-Profiler-CLI"],
  "extends": [
    "config:best-practices"
  ]
};