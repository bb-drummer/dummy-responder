import DefaultTheme from 'vitepress/theme'
import './custom.css'
import { h, onMounted } from 'vue'
import { theme } from 'vitepress-openapi/client'
import 'vitepress-openapi/dist/style.css'

//export default DefaultTheme

export default {
  extends: DefaultTheme,
  Layout: () => {
    return h(DefaultTheme.Layout, null, {
      // https://vitepress.dev/guide/extending-default-theme#layout-slots
    })
  },
  async enhanceApp({ app, router, siteData }) {
      theme.enhanceApp({ app }) 
  },
// My code
  setup(app) {
    onMounted(() => {
      // Matomo's JS code
      var _paq = window._paq = window._paq || [];
      /* tracker methods like "setCustomDimension" should be called before "trackPageView" */
      _paq.push(['trackPageView']);
      _paq.push(['enableLinkTracking']);
      (function() {
          var u="//analytics.bjoernbartels.earth/piwik/";
          _paq.push(['setTrackerUrl', u+'matomo.php']);
          _paq.push(['setSiteId', '6']);
          var d=document, g=d.createElement('script'), s=d.getElementsByTagName('script')[0];
          g.async=true; g.src=u+'matomo.js'; s.parentNode.insertBefore(g,s);
      })();
      // end of Matomo's code
    })
  }
// End of my code
}