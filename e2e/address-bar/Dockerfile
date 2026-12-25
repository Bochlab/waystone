# The four desktop browsers on a virtual display, for scripts/test-address-bar.sh.
# The browsers are not pinned on purpose: this checks what people have installed today.
FROM node:26.15.1-trixie-slim@sha256:a74d637856659a6f5bb7e8e815a0c9c0be1901711ae0d0279c1e8a53e8d0c27e AS desktop
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl fonts-dejavu-core gpg openbox xauth xdotool xvfb && rm -rf /var/lib/apt/lists/*

FROM desktop AS browsers
RUN set -e; \
  key() { curl -fsSL "$2" | gpg --dearmor > "/usr/share/keyrings/$1.gpg"; }; \
  key google https://dl.google.com/linux/linux_signing_key.pub; \
  key microsoft https://packages.microsoft.com/keys/microsoft.asc; \
  key mozilla https://packages.mozilla.org/apt/repo-signing-key.gpg; \
  curl -fsSLo /usr/share/keyrings/brave.gpg https://brave-browser-apt-release.s3.brave.com/brave-browser-archive-keyring.gpg; \
  repo() { echo "deb [arch=amd64 signed-by=/usr/share/keyrings/$1.gpg] $2" > "/etc/apt/sources.list.d/$1.list"; }; \
  repo google 'https://dl.google.com/linux/chrome/deb/ stable main'; \
  repo microsoft 'https://packages.microsoft.com/repos/edge stable main'; \
  repo mozilla 'https://packages.mozilla.org/apt mozilla main'; \
  repo brave 'https://brave-browser-apt-release.s3.brave.com/ stable main'; \
  printf 'Package: *\nPin: origin packages.mozilla.org\nPin-Priority: 1000\n' > /etc/apt/preferences.d/mozilla; \
  apt-get update; \
  apt-get install -y --no-install-recommends google-chrome-stable microsoft-edge-stable brave-browser firefox; \
  rm -rf /var/lib/apt/lists/*
USER node
ENV LC_ALL=C.UTF-8
WORKDIR /app/e2e
