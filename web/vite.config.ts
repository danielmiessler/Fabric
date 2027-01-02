import adapter from '@sveltejs/adapter-auto';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { escapeSvelte, mdsvex, type MdsvexOptions } from 'mdsvex';
import rehypeAutolinkHeadings from 'rehype-autolink-headings';
import rehypeExternalLinks from 'rehype-external-links';
import rehypeSlug from 'rehype-slug';
import rehypeUnwrapImages from 'rehype-unwrap-images';
import { getSingletonHighlighter } from 'shiki';
import dracula from 'shiki/themes/dracula.mjs';
import { defineConfig } from 'vite';

// Get the Fabric base URL from environment variable with fallback
const FABRIC_BASE_URL = process.env.FABRIC_BASE_URL || 'http://localhost:8080';

// Initialize Shiki highlighter
const initializeHighlighter = async () => {
  try {
    return await getSingletonHighlighter({
      themes: ['dracula'],
      // "powershell" is necessary for the code example in about/README.md.
      // Shiki gives an error and shows plain text if a language is not here.
      langs: ['javascript', 'typescript', 'svelte', 'markdown', 'bash', 'go', 'text', 'python', 'rust', 'c', 'c++', 'shell', 'ruby', 'json', 'html', 'css', 'java', 'sql', 'toml', 'yaml', 'powershell']
    });
  } catch (error) {
    console.error('Failed to initialize Shiki highlighter:', error);
    return null;
  }
};

let shikiHighlighterPromise = initializeHighlighter();

const mdsvexOptions: MdsvexOptions = {
  extensions: ['.md', '.svx'],
  smartypants: {
    quotes: true,
    ellipses: true,
    backticks: true,
    dashes: true,
  },
  highlight: {
    highlighter: async (code, lang) => {
      try {
        const highlighter = await shikiHighlighterPromise;
        if (!highlighter) {
          console.warn('Shiki highlighter not available, falling back to plain text');
          return `<pre><code>${code}</code></pre>`;
        }
        const html = escapeSvelte(highlighter.codeToHtml(code, { lang: lang ?? 'text', theme: dracula }));
        return `{@html \`${html}\`}`;
      } catch (error) {
        console.error('Failed to highlight code:', error);
        return `<pre><code>${code}</code></pre>`;
      }
    }
  },
  rehypePlugins: [
    rehypeSlug,
    rehypeUnwrapImages,
    [rehypeAutolinkHeadings, {behavior: 'wrap'}],
    [rehypeExternalLinks, {
      target: '_blank',
      rel: ['nofollow', 'noopener', 'noreferrer']
    }]
    // mdsvex uses the types of an older version of unified. The plugins operate
    // correctly, but their types do not agree.
  ] as unknown as MdsvexOptions['rehypePlugins'],
};

// CAUTION: Lightning CSS minifies the CSS, and it refuses a pseudo-class that
// comes after a pseudo-element. Do not use a Tailwind class that puts the two
// in that order, such as `file:disabled:opacity-50`, because Lightning CSS
// stops the build on the `::file-selector-button:disabled` selector that the
// class produces. See https://github.com/parcel-bundler/lightningcss/issues/1292
// The Skeleton 2 Tailwind plugin made that selector on its own, and Skeleton 5
// does not, so the project no longer needs a different minifier.

export default defineConfig({
  // Tailwind 4 gives a Vite plugin, which replaces the PostCSS setup. It must
  // come before sveltekit() so that it can process the styles in components.
  plugins: [
    tailwindcss(),
    sveltekit({
      extensions: ['.svelte', '.md', '.svx'],
      // SvelteKit 3 replaced the built-in $lib alias with the #lib subpath
      // import. This alias keeps the $lib imports in operation. SvelteKit shows
      // a deprecation warning for it.
      alias: { $lib: 'src/lib' },
      adapter: adapter(),
      // The Content Security Policy is a second barrier for the chat view,
      // which shows model output through {@html}. In 'auto' mode, SvelteKit
      // adds a nonce or a hash for its own inline scripts. Inline styles stay
      // permitted, because Tailwind and Shiki use them. The app has no form,
      // thus 'form-action' is 'none'.
      csp: {
        mode: 'auto',
        directives: {
          'script-src': ['self'],
          'object-src': ['none'],
          'base-uri': ['self'],
          'form-action': ['none'],
          'frame-ancestors': ['self'],
          // A remote image in a model reply can send chat data to its host.
          // Only the badge and screenshot hosts on the About and Posts pages
          // can serve images. The shields.io paths do not include /endpoint,
          // which fetches a URL from the request.
          'img-src': [
            'self',
            'data:',
            'https://img.shields.io/badge/',
            'https://img.shields.io/github/',
            'https://img.shields.io/twitter/',
            'https://github.com',
            'https://*.githubusercontent.com'
          ],
          'connect-src': ['self']
        }
      },
      prerender: {
        handleHttpError: ({ path, referrer, message }) => {
          // Log the error for debugging
          console.warn(`HTTP error during prerendering: ${message}\nPath: ${path}\nReferrer: ${referrer}`);

          // ignore 404 for specific case
          if (path === '/not-found' && referrer === '/') {
            return;
          }

          // otherwise fail
          throw new Error(message);
        },
      },
      preprocess: [
        vitePreprocess({
          script: true,
        }),
        mdsvex(mdsvexOptions)
      ]
    })
  ],
  define: {
    'process.env': {
      NODE_ENV: JSON.stringify(process.env.NODE_ENV)
    },
    'process.platform': JSON.stringify(process.platform),
    'process.cwd': JSON.stringify('/'),
    'process.browser': true,
    'process': {
      cwd: () => ('/')
    },
    // Inject Fabric configuration for client-side access
    '__FABRIC_CONFIG__': {
      FABRIC_BASE_URL: JSON.stringify(FABRIC_BASE_URL)
    }
  },
  resolve: {
    // Vitest uses the server build of Svelte by default, which cannot mount a
    // component. The condition is only for tests, because it changes the SSR build.
    ...(process.env.VITEST && { conditions: ['browser'] }),
    alias: {
      process: 'process/browser'
    }
  },
  server: {
    fs: {
      allow: ['..']  // allows importing from the parent directory
    },
    proxy: {
      '/api': {
        target: FABRIC_BASE_URL,
        changeOrigin: true,
        timeout: 900000,
        rewrite: (path) => path.replace(/^\/api/, ''),
        configure: (proxy, _options) => {
          proxy.on('error', (err, req, res) => {
            console.log('proxy error', err);
            if (!('writeHead' in res)) return;
            res.writeHead(500, {
              'Content-Type': 'text/plain',
            });
            res.end('Something went wrong. The backend server may not be running.');
          });
        }
      },
      '^/(patterns|models|sessions)/names': {
        target: FABRIC_BASE_URL,
        changeOrigin: true,
        timeout: 900000,
        configure: (proxy, _options) => {
          proxy.on('error', (err, req, res) => {
            console.log('proxy error', err);
            if (!('writeHead' in res)) return;
            res.writeHead(500, {
              'Content-Type': 'application/json',
            });
            res.end(JSON.stringify({ error: 'Backend server not running', names: [] }));
          });
        }
      }
    },
    watch: {
      usePolling: true,
      interval: 100,
      ignored: ['**/node_modules/**', '**/dist/**', '**/.git/**', '**/.svelte-kit/**']
    }
  },
  build: {
    commonjsOptions: {
      transformMixedEsModules: true
    },
    target: 'esnext',
    minify: true,
    rollupOptions: {
      output: {
        format: 'es'
      }
    }
  }
});
