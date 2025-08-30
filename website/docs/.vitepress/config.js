import { withMermaid } from "vitepress-plugin-mermaid";

export default withMermaid({
  lang: 'en-US',
  title: 'Dummy Responder',
  description: 'Configurable Mock Service for Testing',
  //srcDir: './website',
  outDir: '../dist',
  themeConfig: {
    head: [['link', { rel: 'icon', href: '/favicon.ico' }]],
    lastUpdated: true,
    editLink: {
      pattern: 'https://github.com/your-org/dummy-responder/edit/main/website/docs/:path',
      text: 'Edit this page on GitHub'
    },
    search: {
      provider: 'local'
    },
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'Copyright © 2024 Dummy Responder Project'
    },
    nav: [
      { text: 'Home', link: '/' },
      { text: 'User Guide', link: '/user-guide' },
      { text: 'Documentation', link: '/arc42' },
      { text: 'Developer Guide', link: '/developer-guide' },
      { text: 'API Docs', link: 'http://localhost:8080/swagger/' }
    ],
    sidebar: [
      {
        text: 'Getting Started',
        items: [
          { text: 'Overview', link: '/' },
          { text: 'User Guide', link: '/user-guide' },
          { text: 'Quick Examples', link: '/user-guide#quick-start' }
        ]
      },
      {
        text: 'Documentation',
        items: [
          { text: 'User Guide', link: '/user-guide' },
          { text: 'Configuration Reference', link: '/configuration' },
          { text: 'Architecture (arc42)', link: '/arc42' },
          { text: 'Product Requirements', link: '/prd' },
          { text: 'API Documentation', link: 'http://localhost:8080/swagger/' }
        ]
      },
      {
        text: 'Development',
        items: [
          { text: 'Developer Guide', link: '/developer-guide' },
          { text: 'Contributing', link: '/developer-guide#contributing' },
          { text: 'Testing', link: '/developer-guide#testing-strategies' }
        ]
      },
      {
        text: 'External Links',
        items: [
          { text: 'GitHub Repository', link: 'https://github.com/your-org/dummy-responder' },
          { text: 'Docker Hub', link: 'https://hub.docker.com/r/your-org/dummy-responder' },
          { text: 'Issues & Support', link: 'https://github.com/your-org/dummy-responder/issues' }
        ]
      },
      {
        text: 'Legacy',
        collapsed: true,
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
