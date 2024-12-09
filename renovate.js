module.exports = {
  platform: "azure",
  onboarding: true,
  endpoint: "https://dev.azure.com/ThijmenBrand/",
  token: "${RENOVATE_TOKEN}",
  hostRules: [
    {
      hostType: 'npm',
      matchHost: 'pkgs.dev.azure.com',
      username: 'apikey',
      password: process.env.RENOVATE_TOKEN,
    },
  ],
  repositories: ['S-A-RB01-CMK%20Application%20Profiler/Application-Profiler-CLI'],
  enabledManagers: ["gomod"], // Enable Go module manager
  packageRules: [
    {
      matchManagers: ["gomod"],
      matchUpdateTypes: ["minor", "patch"],
      automerge: false, // Optional: Automatically merge minor/patch updates
    }
  ],
  extends: [
    "config:best-practices"
  ]
};