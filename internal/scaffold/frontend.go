package scaffold

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// npmPackage lists the npm versions generated frontends use. It is a real
// package.json so Dependabot can propose updates.
//
//go:embed npm/package.json
var npmPackage []byte

var npmVersions = func() map[string]string {
	var pkg struct{ Dependencies, DevDependencies map[string]string }
	if err := json.Unmarshal(npmPackage, &pkg); err != nil {
		panic("scaffold: npm/package.json: " + err.Error())
	}
	versions := map[string]string{}
	for _, m := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
		for name, version := range m {
			versions[name] = version
		}
	}
	return versions
}()

// npmVersion returns the pinned version of an npm package.
func npmVersion(name string) string {
	version, ok := npmVersions[name]
	if !ok {
		panic("scaffold: npm/package.json has no version for " + name)
	}
	return version
}

func renderFrontend(files map[string][]byte, d data) error {
	dependencies := map[string]string{}
	development := map[string]string{"vite": npmVersion("vite")}
	var config, main, component string
	switch d.Frontend {
	case "react":
		dependencies["react"] = npmVersion("react")
		dependencies["react-dom"] = npmVersion("react-dom")
		development["@vitejs/plugin-react"] = npmVersion("@vitejs/plugin-react")
		config = `import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
export default defineConfig({ plugins: [react()], build: { manifest: true__INPUT__ }, server: { origin: process.env.VITE_DEV_SERVER_URL, proxy: { '/api': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080', '/health': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080' } } });
`
		main = `import React from 'react';
import { createRoot } from 'react-dom/client';
import App from './App.jsx';
import './style.css';
createRoot(document.getElementById('app')).render(<App />);
`
		component = `import { useState } from 'react';
export default function App() {
 const [message, setMessage] = useState('Your Golar frontend is ready.');
 async function greet() {
  try {
   const response = await fetch('/api/hello');
   if (!response.ok) throw new Error(await response.text());
   setMessage((await response.json()).message);
  } catch (error) { setMessage(error.message); }
 }
 return <main><h1>Golar + React</h1><p>{message}</p><button onClick={greet}>Call API</button></main>;
}
`
		files["frontend/src/App.jsx"] = []byte(component)
		files["frontend/src/main.jsx"] = []byte(main)
	case "vue":
		dependencies["vue"] = npmVersion("vue")
		development["@vitejs/plugin-vue"] = npmVersion("@vitejs/plugin-vue")
		config = `import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
export default defineConfig({ plugins: [vue()], build: { manifest: true__INPUT__ }, server: { origin: process.env.VITE_DEV_SERVER_URL, proxy: { '/api': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080', '/health': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080' } } });
`
		main = `import { createApp } from 'vue';
import App from './App.vue';
import './style.css';
createApp(App).mount('#app');
`
		component = `<script setup>
import { ref } from 'vue';
const message = ref('Your Golar frontend is ready.');
async function greet() {
 try {
  const response = await fetch('/api/hello');
  if (!response.ok) throw new Error(await response.text());
  message.value = (await response.json()).message;
 } catch (error) { message.value = error.message; }
}
</script>
<template><main><h1>Golar + Vue</h1><p>{{ message }}</p><button @click="greet">Call API</button></main></template>
`
		files["frontend/src/App.vue"] = []byte(component)
		files["frontend/src/main.js"] = []byte(main)
	case "svelte":
		dependencies["svelte"] = npmVersion("svelte")
		development["@sveltejs/vite-plugin-svelte"] = npmVersion("@sveltejs/vite-plugin-svelte")
		config = `import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
export default defineConfig({ plugins: [svelte()], build: { manifest: true__INPUT__ }, server: { origin: process.env.VITE_DEV_SERVER_URL, proxy: { '/api': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080', '/health': process.env.GOLAR_BACKEND_URL || 'http://localhost:8080' } } });
`
		main = `import { mount } from 'svelte';
import App from './App.svelte';
import './style.css';
mount(App, { target: document.getElementById('app') });
`
		component = `<script>
let message = $state('Your Golar frontend is ready.');
async function greet() {
 try {
  const response = await fetch('/api/hello');
  if (!response.ok) throw new Error(await response.text());
  message = (await response.json()).message;
 } catch (error) { message = error.message; }
}
</script>
<main><h1>Golar + Svelte</h1><p>{message}</p><button onclick={greet}>Call API</button></main>
`
		files["frontend/src/App.svelte"] = []byte(component)
		files["frontend/src/main.js"] = []byte(main)
	}
	// Web pages are rendered by Go, so the bundle's entry is the script itself
	// and its manifest key matches {{vite "src/main.js"}}; single-page apps
	// build index.html.
	input := ""
	if d.Template == "web" {
		entry := "src/main.js"
		if d.Frontend == "react" {
			entry = "src/main.jsx"
		}
		input = ", rollupOptions: { input: '" + entry + "' }"
	}
	config = strings.Replace(config, "__INPUT__", input, 1)
	pkg := map[string]any{"name": d.Name + "-frontend", "private": true, "version": "0.0.0", "type": "module", "engines": map[string]string{"node": "^20.19.0 || ^22.12.0 || >=24"}, "scripts": map[string]string{"dev": "vite", "build": "vite build", "preview": "vite preview"}, "dependencies": dependencies, "devDependencies": development}
	body, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	files["frontend/package.json"] = body
	files["frontend/vite.config.js"] = []byte(config)
	entry := "/src/main.js"
	if d.Frontend == "react" {
		entry = "/src/main.jsx"
	}
	files["frontend/index.html"] = []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>` + d.Name + `</title></head><body><div id="app"></div><script type="module" src="` + entry + `"></script></body></html>`)
	files["frontend/frontend.go"] = []byte(`// Package frontend gives the server the built frontend. golar build compiles
// it into the binary with -tags golar_embed; other builds, such as golar serve
// and go run, read frontend/dist from disk, so development needs no build.
package frontend

import "io/fs"

// FS holds the contents of dist in binaries built with -tags golar_embed, and
// is nil otherwise.
var FS fs.FS
`)
	files["frontend/embed.go"] = []byte(`//go:build golar_embed

package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func init() {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	FS = sub
}
`)
	files["frontend/src/style.css"] = []byte(`body{font-family:system-ui,sans-serif;background:#f4f5f7;color:#17202a;margin:0}main{max-width:640px;margin:10vh auto;padding:2rem;background:white;border-radius:12px}button,input{font:inherit;padding:.65rem;margin:.5rem 0}label{display:block}input{display:block}button{cursor:pointer}`)
	return nil
}

// FrontendFiles renders the frontend/ files of a project with the given
// options, for adding a frontend to an existing project.
func FrontendFiles(o Options) (map[string][]byte, error) {
	o, err := Normalize(o)
	if err != nil {
		return nil, err
	}
	if o.Frontend == "none" {
		return nil, fmt.Errorf("choose a frontend: react, vue or svelte")
	}
	files := map[string][]byte{}
	if err := renderFrontend(files, data{Options: o}); err != nil {
		return nil, err
	}
	return files, nil
}
