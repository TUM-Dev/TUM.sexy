TUM.sexy
========

[![CI](https://github.com/TUM-Dev/TUM.sexy/actions/workflows/master.yml/badge.svg)](https://github.com/TUM-Dev/TUM.sexy/actions/workflows/master.yml)

Code of https://tum.sexy. A website providing some links, redirects and tools regarding the Technical University Munich

<p>
  <img src="docs/screenshots/desktop-light.png" alt="The tum.sexy start page on desktop in light mode" width="640">
  <img src="docs/screenshots/mobile-light.png" alt="The tum.sexy start page on a phone in light mode" width="185">
</p>
<p>
  <img src="docs/screenshots/desktop-dark.png" alt="The tum.sexy start page on desktop in dark mode" width="640">
  <img src="docs/screenshots/mobile-dark.png" alt="The tum.sexy start page on a phone in dark mode" width="185">
</p>

**Redirects** like
* hunger.tum.sexy → TUM.menu
* c.tum.sexy → TUM Online
* ds.tum.sexy → Diskrete Strukturen Übungsseite
* ...

**Projects** like
* CalProxy: Removes clutter from TUMOnline Calendar and optimizes it (https://cal.tum.app/)

### Contributing

:construction_worker: YOU can add and **update** all the redirects YOURSELF with ease (since to our epicworkingautomagicredirectingpowerscript :sunglasses:)!

Take a look at the [redirect/](https://github.com/TUM-Dev/TUM.sexy/tree/master/redirect) folder for more details!

You can also take a look at the [good first issue](https://github.com/TUM-Dev/TUM.sexy/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) label to identify good issues to start with.

### Development

The site is a single Go binary. It picks the page by the `Host` header, so run it and pass one:

```sh
go run . -addr :8080
curl -H 'Host: tum.sexy' localhost:8080              # front page
curl -I -H 'Host: hunger.tum.sexy' localhost:8080    # redirect
```

### Tests

`go test ./...` checks the redirect rules. `e2e/` holds black-box HTTP tests that run against any running instance of the site:

```sh
docker build -t tumsexy . && docker run -d -p 127.0.0.1:8080:80 tumsexy
cd e2e && E2E_BASE_URL=http://127.0.0.1:8080 go test -v ./...
```

### Contributors

[![](https://contrib.rocks/image?repo=TUM-Dev/TUM.sexy)](https://github.com/TUM-Dev/TUM.sexy/graphs/contributors)
