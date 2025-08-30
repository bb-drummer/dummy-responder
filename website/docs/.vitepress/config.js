import { withMermaid } from "vitepress-plugin-mermaid";

export default withMermaid({
  lang: 'en-US',
  title: '[dummy-responder]',
  description: 'Website for **[dummy-responder]**',
  //srcDir: './website',
  outDir: '../dist',
  themeConfig: {
    head: [['link', { rel: 'icon', href: '/favicon.ico' }]],
    lastUpdated: true,
    editLink: {
      pattern: 'https://gitlab.bjoernbartels.earth/devops/dummy-responder/-/edit/master/website/docs/:path',
      text: 'Edit this page on our GitLab'
    },
    search: {
      provider: 'local'
    },
    footer: {
      message: 'Released under MIT Licence... (see LICENSE.md).',
      copyright: 'Copyright © 2025 [bjoernbartels.earth]'
    },
    nav: [
      { text: 'Home', link: '/index' },
    ],
    sidebar: [
      { text: 'Home', link: '/index' },
      {
        text: 'Code of Conduct',
        collapsed: true,
        link: '/CODE-OF-CONDUCT'
      },
      {
        text: 'Contributing',
        collapsed: true,
        link: '/CONTRIBUTING'
      },
      {
        text: 'License',
        collapsed: true,
        link: '/LICENSE'
      }
    ]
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
