# Use an Arch Linux base image
FROM archlinux:latest

# Build args
ARG USER_NAME=kverb
ARG USER_UID=1000
ARG USER_GID=1000
ARG EXTRA_PKGS=""

# 1. INITIAL SETUP, KEYRING FIX, & SUDO
# We MUST do this first so the user and subsequent package installs have a valid trust database.
# 1. INITIAL SETUP, KEYRING FIX, & SUDO
RUN pacman-key --init && \
    pacman-key --populate archlinux && \
    pacman -Sy --noconfirm archlinux-keyring && \
    pacman -Syu --noconfirm sudo && \
    groupadd -g "${USER_GID}" "${USER_NAME}" && \
    useradd -m -u "${USER_UID}" -g "${USER_GID}" "${USER_NAME}" && \
    echo "${USER_NAME} ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers

# 2. SYSTEM UPGRADE & CORE TOOLING
# We group the mirror optimization with the system upgrade to ensure consistency.
RUN pacman -Syu --noconfirm \
    base-devel \
    git \
    git-delta \
    fish \
    less \
    tig \
    tmux \
    vim \
    xh \
    gnupg \
    openssh && \
    pacman -Scc --noconfirm

# 3. AUR HELPER (yay)
# Switch to user early to handle AUR builds.
USER ${USER_NAME}
WORKDIR /home/${USER_NAME}

RUN git clone https://aur.archlinux.org/yay-bin.git /tmp/yay-bin && \
    cd /tmp/yay-bin && \
    makepkg -si --noconfirm && \
    rm -rf /tmp/yay-bin

# 4. CUSTOM CONFIGURATION & DOTFILES
# We move these later in the file so that if you change a gitconfig or starship.toml, 
# Docker doesn't have to re-run the entire pacman/yay install process.
COPY --chown=root:root config/makepkg.conf /etc/makepkg.conf
COPY --chown=${USER_NAME}:${USER_NAME} dotfiles /home/${USER_NAME}
COPY --chown=${USER_NAME}:${USER_NAME} dotfiles/.config/gitconfig /home/${USER_NAME}/.gitconfig
COPY --chown=${USER_NAME}:${USER_NAME} config/starship.toml /home/${USER_NAME}/.config/starship.toml

# 5. INSTALL TOOLS (AUR & REPO)
RUN yay -S --noconfirm \
    helix \
    jq \
    starship \
    zoxide \
    eza \
    ranger \
    ripgrep \
    fd \
    fzf \
    lazygit \
    github-cli \
    pacseek \
    bat \
    ${EXTRA_PKGS} && \
    yay -Scc --noconfirm

# 6. DYNAMIC SECTIONS (Node, Bun, Go, etc.)
# Note: stubs assume the non-root user (${USER_NAME}) is active
WORKDIR /workspace
# ---------------------
# dockerfile stub template for Node-related packages. 

# on arch, we want to use pacman, not npm for globally installed npm packages
RUN yay -S --noconfirm \
    nodejs \
    npm \
    eslint \
    eslint-language-server \
    prettier \
    tailwindcss-language-server \
    typescript \
    typescript-language-server \
    vscode-css-languageserver  \
    vscode-html-languageserver \
    pnpm \
    yarn

# ---------------------

# Fix GPG directory permissions (important for mounted volumes)
RUN mkdir -p /home/${USER_NAME}/.gnupg && chmod 700 /home/${USER_NAME}/.gnupg

# Open a shell when the container starts
CMD ["/usr/bin/fish"]
