import { withMermaid } from "vitepress-plugin-mermaid";

export default withMermaid({
  lang: 'en-US',
  title: '[dummy-responder]',
  description: 'Configurable Mock Service for Testing',
  //srcDir: './website',
  outDir: '../dist',
  themeConfig: {
    head: [['link', { rel: 'icon', href: '/favicon.ico' }]],
    lastUpdated: true,
    editLink: {
      pattern: 'https://gitlab.bjoernbartels.earth/devops/dummy-responder/-/edit/master/website/docs/:path',
      text: 'Edit this page on GitLab'
    },
    search: {
      provider: 'local'
    },
    footer: {
      message: 'Version: <VERSION> - Released under the MIT License... (see LICENSE.md)',
      copyright: `Copyright © ${new Date().getFullYear()} [bjoernbartels.earth]`
    },
    nav: [
      { text: 'User Guide', link: '/user-guide' },
      { text: 'Documentation', link: '/arc42' },
      { text: 'Developer Guide', link: '/developer-guide' },
      { text: 'API Docs', link: 'http://api.responder.bjoernbartels.tech/swagger/' },
      { text: '@GitLab', link: 'https://gitlab.bjoernbartels.earth/devops/dummy-responder' }
    ],
    sidebar: [
      {
        text: 'Getting Started',
        collapsed: false,
        items: [
          { text: 'User Guide', link: '/user-guide' },
          { text: 'Quick Examples', link: '/user-guide#quick-start' }
        ]
      },
      {
        text: 'Documentation',
        collapsed: true,
        items: [
          { text: 'Configuration Reference', link: '/configuration' },
          { text: 'Architecture (arc42)', link: '/arc42' },
          { text: 'Product Requirements', link: '/prd' },
          { text: 'API Documentation', link: 'http://api.responder.bjoernbartels.tech/swagger/' }
        ]
      },
      {
        text: 'Development',
        collapsed: true,
        items: [
          { text: 'Developer Guide', link: '/developer-guide' },
          { text: 'Contributing', link: '/developer-guide#contributing' },
          { text: 'Testing', link: '/developer-guide#testing-strategies' }
        ]
      },
      {
        text: 'External Links',
        collapsed: true,
        items: [
          { text: 'Repository', link: 'https://gitlab.bjoernbartels.earth/devops/dummy-responder' },
          { text: 'Docker Hub', link: 'https://hub.docker.com/r/bbdrummer/dummy-responder' },
          { text: 'Issues & Support', link: 'https://gitlab.bjoernbartels.earth/devops/dummy-responder/-/issues' }
        ]
      },
      {
        text: 'Legacy',
        collapsed: false,
        items: [
          { text: 'Code of Conduct', link: '/CODE-OF-CONDUCT' },
          { text: 'Contributing', link: '/CONTRIBUTING' },
          { text: 'License', link: '/LICENSE' }
        ]
      }
    ]
  },
  outline: {
    level: 'deep'
  },
  markdown: {
    mermaid: true
  },
  // optionally, you can pass MermaidConfig
  mermaid: {
    theme: {
      default: 'dark'
    }
  },
  // optionally set additional config for plugin itself with MermaidPluginConfig
  mermaidPlugin: {
    class: "mermaid my-class", // set additional css classes for parent container 
  }
});
