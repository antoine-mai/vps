#!/usr/bin/env bash
set -euo pipefail

APP_NAME="mthan-vps"
CTL_NAME="mthanctl"
SERVICE_NAME="mthan-vps"
DIST_URL="${DIST_URL:-https://cdn.jsdelivr.net/gh/antoine-mai/mthan-tools-vps@main/public/dist}"
BINARY_URL="${BINARY_URL:-${DIST_URL}/${APP_NAME}}"
CTL_BINARY_URL="${CTL_BINARY_URL:-${DIST_URL}/${CTL_NAME}}"
INSTALL_PATH="${INSTALL_PATH:-/usr/local/bin/${APP_NAME}}"
CTL_INSTALL_PATH="${CTL_INSTALL_PATH:-/usr/local/bin/${CTL_NAME}}"
SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}@.service"
ROOT_ADDR="${ROOT_ADDR:-:2205}"
ROOT_SERVICE_UNIT=""
REINSTALL=0
LOG_FILE="${INSTALL_LOG:-/tmp/mthan-vps-install.log}"
APT_UPDATED=0

IS_TTY=0
if [[ -t 1 && "${TERM:-dumb}" != "dumb" ]]; then
  IS_TTY=1
fi

C_RESET=""
C_BOLD=""
C_DIM=""
C_GREEN=""
C_YELLOW=""
C_RED=""
C_CYAN=""
if [[ "${IS_TTY}" -eq 1 && -z "${NO_COLOR:-}" ]]; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  C_DIM=$'\033[2m'
  C_GREEN=$'\033[32m'
  C_YELLOW=$'\033[33m'
  C_RED=$'\033[31m'
  C_CYAN=$'\033[36m'
fi

STEP_LABELS=()
STEP_FUNCS=()
STEP_STATES=()
STEP_NOTES=()
STEP_NOTE=""
CHECKLIST_DRAWN=0

usage() {
  cat <<EOF
Usage: install.sh [--reinstall]

Options:
  --reinstall   Stop old service instances, replace binaries, recreate service files, and restart root service.
  -h, --help    Show this help message.

Environment:
  ROOT_ADDR         Root panel bind address. Default: ${ROOT_ADDR}
  DIST_URL          Base URL for both binaries. Default: ${DIST_URL}
  BINARY_URL        Full URL for ${APP_NAME}. Default: ${BINARY_URL}
  CTL_BINARY_URL    Full URL for ${CTL_NAME}. Default: ${CTL_BINARY_URL}
  INSTALL_PATH      Install path for ${APP_NAME}. Default: ${INSTALL_PATH}
  CTL_INSTALL_PATH  Install path for ${CTL_NAME}. Default: ${CTL_INSTALL_PATH}
  INSTALL_LOG       Path to detailed installer log. Default: ${LOG_FILE}
EOF
}

parse_args() {
  for arg in "$@"; do
    case "${arg}" in
      --reinstall)
        REINSTALL=1
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        echo "unknown argument: ${arg}" >&2
        usage >&2
        exit 1
        ;;
    esac
  done
}

require_root() {
  if [[ "${EUID}" -eq 0 ]]; then
    return
  fi

  echo "${SERVICE_NAME} installer must be run as root" >&2
  exit 1
}

require_command() {
  local command_name="$1"

  if ! command -v "${command_name}" >/dev/null 2>&1; then
    echo "missing required command: ${command_name}" >&2
    exit 1
  fi
}

register_step() {
  STEP_LABELS+=("$1")
  STEP_FUNCS+=("$2")
  STEP_STATES+=("pending")
  STEP_NOTES+=("")
}

truncate_note() {
  local text="$1"
  local max_len=36
  if [[ "${#text}" -gt "${max_len}" ]]; then
    printf '%s...' "${text:0:$((max_len - 3))}"
  else
    printf '%s' "${text}"
  fi
}

format_step_line() {
  local idx="$1"
  local num=$((idx + 1))
  local label="${STEP_LABELS[$idx]}"
  local state="${STEP_STATES[$idx]}"
  local note="${STEP_NOTES[$idx]}"
  local icon=""
  local suffix=""

  if [[ -n "${note}" ]]; then
    note="$(truncate_note "${note}")"
  fi

  case "${state}" in
    pending)
      icon="${C_DIM}[ ]${C_RESET}"
      printf '  %s %2d. %s' "${icon}" "${num}" "${label}"
      ;;
    running)
      icon="${C_CYAN}[>]${C_RESET}"
      suffix="${C_CYAN}installing...${C_RESET}"
      printf '  %s %2d. %s  %s' "${icon}" "${num}" "${C_BOLD}${label}${C_RESET}" "${suffix}"
      ;;
    done)
      icon="${C_GREEN}[✓]${C_RESET}"
      if [[ -n "${note}" ]]; then
        suffix="  ${C_DIM}${note}${C_RESET}"
      fi
      printf '  %s %2d. %s%s' "${icon}" "${num}" "${label}" "${suffix}"
      ;;
    warn)
      icon="${C_YELLOW}[!]${C_RESET}"
      if [[ -n "${note}" ]]; then
        suffix="  ${C_YELLOW}${note}${C_RESET}"
      fi
      printf '  %s %2d. %s%s' "${icon}" "${num}" "${label}" "${suffix}"
      ;;
    fail)
      icon="${C_RED}[✗]${C_RESET}"
      if [[ -n "${note}" ]]; then
        suffix="  ${C_RED}${note}${C_RESET}"
      fi
      printf '  %s %2d. %s%s' "${icon}" "${num}" "${label}" "${suffix}"
      ;;
  esac
}

render_checklist() {
  local count="${#STEP_LABELS[@]}"
  if [[ "${IS_TTY}" -eq 1 && "${CHECKLIST_DRAWN}" -eq 1 ]]; then
    printf '\033[%dA' "${count}"
  fi

  local i
  for ((i = 0; i < count; i++)); do
    if [[ "${IS_TTY}" -eq 1 ]]; then
      printf '\r\033[K'
    fi
    format_step_line "${i}"
    printf '\n'
  done

  CHECKLIST_DRAWN=1
}

run_steps() {
  local count="${#STEP_LABELS[@]}"
  local i rc

  printf '%sMThan VPS Installer%s\n' "${C_BOLD}" "${C_RESET}"
  printf '%sLog file: %s%s\n\n' "${C_DIM}" "${LOG_FILE}" "${C_RESET}"
  printf '%sInstallation checklist (%d steps):%s\n' "${C_BOLD}" "${count}" "${C_RESET}"
  render_checklist

  if [[ "${IS_TTY}" -eq 0 ]]; then
    printf '\nProgress:\n'
  fi

  for ((i = 0; i < count; i++)); do
    STEP_STATES[$i]="running"
    STEP_NOTES[$i]=""
    STEP_NOTE=""

    if [[ "${IS_TTY}" -eq 1 ]]; then
      render_checklist
    fi

    {
      echo "============================================================"
      echo "[Step $((i + 1))/${count}] ${STEP_LABELS[$i]}"
      echo "============================================================"
    } >>"${LOG_FILE}"

    if "${STEP_FUNCS[$i]}" >>"${LOG_FILE}" 2>&1; then
      rc=0
    else
      rc=$?
    fi

    if [[ "${rc}" -eq 0 ]]; then
      STEP_STATES[$i]="done"
      STEP_NOTES[$i]="${STEP_NOTE:-done}"
    elif [[ "${rc}" -eq 2 ]]; then
      STEP_STATES[$i]="warn"
      STEP_NOTES[$i]="${STEP_NOTE:-warning}"
    else
      STEP_STATES[$i]="fail"
      STEP_NOTES[$i]="${STEP_NOTE:-failed}"
      if [[ "${IS_TTY}" -eq 1 ]]; then
        render_checklist
      else
        format_step_line "${i}"
        printf '\n'
      fi
      printf '\n%sInstallation failed at step %d (%s).%s\n' "${C_RED}" "$((i + 1))" "${STEP_LABELS[$i]}" "${C_RESET}" >&2
      printf 'Recent log output (%s):\n' "${LOG_FILE}" >&2
      tail -n 30 "${LOG_FILE}" >&2 || true
      exit 1
    fi

    if [[ "${IS_TTY}" -eq 1 ]]; then
      render_checklist
    else
      format_step_line "${i}"
      printf '\n'
    fi
  done
}

apt_update_once() {
  if [[ "${APT_UPDATED}" -eq 0 ]]; then
    apt-get update || return 1
    APT_UPDATED=1
  fi
}

has_libcrypt() {
  if command -v ldconfig >/dev/null 2>&1 && ldconfig -p 2>/dev/null | grep -q 'libcrypt\.so\.1'; then
    return 0
  fi

  [[ -e /lib/libcrypt.so.1 ]] ||
    [[ -e /usr/lib/libcrypt.so.1 ]] ||
    [[ -e /lib64/libcrypt.so.1 ]] ||
    [[ -e /usr/lib64/libcrypt.so.1 ]] ||
    [[ -e /lib/x86_64-linux-gnu/libcrypt.so.1 ]] ||
    [[ -e /usr/lib/x86_64-linux-gnu/libcrypt.so.1 ]]
}

install_libcrypt() {
  if has_libcrypt; then
    echo "libcrypt.so.1 is already installed"
    STEP_NOTE="already installed"
    return 0
  fi

  echo "Missing runtime dependency: libcrypt.so.1"

  if command -v apt-get >/dev/null 2>&1; then
    apt_update_once || return 1
    DEBIAN_FRONTEND=noninteractive apt-get install -y libcrypt1 || return 1
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y libxcrypt-compat || return 1
  elif command -v yum >/dev/null 2>&1; then
    yum install -y libxcrypt-compat || return 1
  elif command -v pacman >/dev/null 2>&1; then
    pacman -Sy --noconfirm libxcrypt-compat || return 1
  elif command -v apk >/dev/null 2>&1; then
    apk add --no-cache libxcrypt-compat || return 1
  else
    echo "unable to install libcrypt.so.1 automatically; install libcrypt1 or libxcrypt-compat and rerun this script" >&2
    STEP_NOTE="unsupported package manager"
    return 1
  fi

  if ! has_libcrypt; then
    echo "libcrypt.so.1 is still missing after package installation" >&2
    STEP_NOTE="libcrypt.so.1 missing"
    return 1
  fi

  STEP_NOTE="installed"
  return 0
}

install_git() {
  if command -v git >/dev/null 2>&1; then
    echo "Git is already installed: $(git --version 2>/dev/null || true)"
    STEP_NOTE="already installed"
    return 0
  fi

  echo "Installing Git..."
  local installed=0

  if command -v apt-get >/dev/null 2>&1; then
    apt_update_once || true
    if DEBIAN_FRONTEND=noninteractive apt-get install -y git; then
      installed=1
    fi
  elif command -v dnf >/dev/null 2>&1; then
    if dnf install -y git; then
      installed=1
    fi
  elif command -v yum >/dev/null 2>&1; then
    if yum install -y git; then
      installed=1
    fi
  elif command -v pacman >/dev/null 2>&1; then
    if pacman -Sy --noconfirm --needed git; then
      installed=1
    fi
  elif command -v apk >/dev/null 2>&1; then
    if apk add --no-cache git; then
      installed=1
    fi
  fi

  if [[ "${installed}" -eq 1 ]] && command -v git >/dev/null 2>&1; then
    local ver
    ver="$(git --version 2>/dev/null | awk '{print $3}' || true)"
    echo "Git installed successfully: $(git --version 2>/dev/null || true)"
    STEP_NOTE="${ver:+v${ver}}"
    return 0
  fi

  echo "Warning: Git could not be installed automatically. Install it manually if needed." >&2
  STEP_NOTE="manual install needed"
  return 2
}

install_caddy() {
  local already=0
  if command -v caddy >/dev/null 2>&1; then
    echo "Caddy is already installed"
    already=1
  elif command -v apt-get >/dev/null 2>&1; then
    echo "Installing Caddy from the official Debian repository"
    apt_update_once || return 1
    DEBIAN_FRONTEND=noninteractive apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gnupg || return 1
    local key_file
    key_file="$(mktemp)"
    curl -1fsSL "https://dl.cloudsmith.io/public/caddy/stable/gpg.key" -o "${key_file}" || { rm -f "${key_file}"; return 1; }
    gpg --batch --yes --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg "${key_file}" || { rm -f "${key_file}"; return 1; }
    rm -f "${key_file}"
    curl -1fsSL "https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt" -o /etc/apt/sources.list.d/caddy-stable.list || return 1
    chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg /etc/apt/sources.list.d/caddy-stable.list || return 1
    apt-get update || return 1
    DEBIAN_FRONTEND=noninteractive apt-get install -y caddy || return 1
  elif command -v dnf >/dev/null 2>&1; then
    echo "Installing Caddy from the official COPR repository"
    dnf install -y dnf-plugins-core || return 1
    dnf -y copr enable @caddy/caddy || return 1
    dnf install -y caddy || return 1
  elif command -v yum >/dev/null 2>&1; then
    echo "Installing Caddy from the official COPR repository"
    yum install -y yum-plugin-copr || return 1
    yum -y copr enable @caddy/caddy || return 1
    yum install -y caddy || return 1
  elif command -v pacman >/dev/null 2>&1; then
    echo "Installing Caddy from the Arch repository"
    pacman -Sy --noconfirm --needed caddy || return 1
  else
    echo "unable to install required Caddy public server on this distribution" >&2
    STEP_NOTE="unsupported distribution"
    return 1
  fi

  if ! command -v caddy >/dev/null 2>&1; then
    echo "Caddy installation did not provide a caddy binary" >&2
    STEP_NOTE="caddy binary missing"
    return 1
  fi

  systemctl enable --now caddy || return 1
  configure_caddy_users_dir || return 1

  local ver
  ver="$(caddy version 2>/dev/null | awk '{print $1}' || true)"
  if [[ "${already}" -eq 1 ]]; then
    STEP_NOTE="already installed${ver:+ (${ver})}"
  else
    STEP_NOTE="${ver:-installed}"
  fi
  return 0
}

install_docker() {
  if command -v docker >/dev/null 2>&1; then
    echo "Docker is already installed"
    systemctl enable --now docker 2>/dev/null || true
    STEP_NOTE="already installed"
    return 0
  fi

  echo "Installing Docker..."
  local installed=0

  if command -v pacman >/dev/null 2>&1; then
    if pacman -Sy --noconfirm --needed docker docker-compose; then
      installed=1
    fi
  else
    if command -v curl >/dev/null 2>&1; then
      if curl -fsSL https://get.docker.com | sh; then
        installed=1
      fi
    elif command -v wget >/dev/null 2>&1; then
      if wget -qO- https://get.docker.com | sh; then
        installed=1
      fi
    fi

    if [[ "${installed}" -eq 0 ]] || ! command -v docker >/dev/null 2>&1; then
      if command -v apt-get >/dev/null 2>&1; then
        apt_update_once || true
        if DEBIAN_FRONTEND=noninteractive apt-get install -y docker.io; then
          installed=1
        fi
      elif command -v dnf >/dev/null 2>&1; then
        if dnf install -y docker; then
          installed=1
        fi
      elif command -v yum >/dev/null 2>&1; then
        if yum install -y docker; then
          installed=1
        fi
      fi
    fi
  fi

  if [[ "${installed}" -eq 1 ]] && command -v docker >/dev/null 2>&1; then
    systemctl enable --now docker 2>/dev/null || true
    local ver
    ver="$(docker --version 2>/dev/null | awk '{print $3}' | tr -d ',' || true)"
    echo "Docker installed successfully: $(docker --version 2>/dev/null || true)"
    STEP_NOTE="${ver:+v${ver}}"
    return 0
  fi

  echo "Warning: Docker could not be installed automatically. Install it manually if needed." >&2
  STEP_NOTE="manual install needed"
  return 2
}

install_podman() {
  if command -v podman >/dev/null 2>&1 && command -v newuidmap >/dev/null 2>&1 && command -v newgidmap >/dev/null 2>&1 && command -v slirp4netns >/dev/null 2>&1 && command -v fuse-overlayfs >/dev/null 2>&1 && command -v crun >/dev/null 2>&1; then
    echo "Podman and rootless dependencies are already installed"
    STEP_NOTE="already installed"
    return 0
  fi

  echo "Installing Podman..."
  local installed=0

  if command -v apt-get >/dev/null 2>&1; then
    apt_update_once || true
    if DEBIAN_FRONTEND=noninteractive apt-get install -y podman uidmap slirp4netns fuse-overlayfs crun; then
      installed=1
    fi
  elif command -v dnf >/dev/null 2>&1; then
    if dnf install -y podman shadow-utils slirp4netns fuse-overlayfs crun; then
      installed=1
    fi
  elif command -v yum >/dev/null 2>&1; then
    if yum install -y podman shadow-utils slirp4netns fuse-overlayfs crun; then
      installed=1
    fi
  elif command -v pacman >/dev/null 2>&1; then
    if pacman -Sy --noconfirm --needed podman shadow slirp4netns fuse-overlayfs crun; then
      installed=1
    fi
  fi

  if [[ "${installed}" -eq 1 ]] && command -v podman >/dev/null 2>&1; then
    local ver
    ver="$(podman --version 2>/dev/null | awk '{print $3}' || true)"
    echo "Podman installed successfully: $(podman --version 2>/dev/null || true)"
    STEP_NOTE="${ver:+v${ver}}"
    return 0
  fi

  echo "Warning: Podman could not be installed automatically. Install it manually if needed." >&2
  STEP_NOTE="manual install needed"
  return 2
}

install_rclone() {
  if command -v rclone >/dev/null 2>&1; then
    echo "rclone is already installed"
    STEP_NOTE="already installed"
    return 0
  fi

  echo "Installing rclone..."
  local installed=0

  if command -v apt-get >/dev/null 2>&1; then
    apt_update_once || true
    if DEBIAN_FRONTEND=noninteractive apt-get install -y rclone; then
      installed=1
    fi
  elif command -v dnf >/dev/null 2>&1; then
    if dnf install -y rclone; then
      installed=1
    fi
  elif command -v yum >/dev/null 2>&1; then
    if yum install -y rclone; then
      installed=1
    fi
  elif command -v pacman >/dev/null 2>&1; then
    if pacman -Sy --noconfirm --needed rclone; then
      installed=1
    fi
  fi

  if [[ "${installed}" -eq 0 ]] || ! command -v rclone >/dev/null 2>&1; then
    echo "Attempting official rclone installation script..."
    if command -v curl >/dev/null 2>&1; then
      curl -fsSL https://rclone.org/install.sh | bash || true
    elif command -v wget >/dev/null 2>&1; then
      wget -qO- https://rclone.org/install.sh | bash || true
    fi
  fi

  if ! command -v rclone >/dev/null 2>&1; then
    echo "rclone installation did not provide an rclone binary" >&2
    STEP_NOTE="rclone binary missing"
    return 1
  fi

  local ver
  ver="$(rclone version 2>/dev/null | head -n 1 | awk '{print $2}' || true)"
  echo "rclone installed successfully: $(rclone version 2>/dev/null | head -n 1)"
  STEP_NOTE="${ver:-installed}"
  return 0
}

configure_caddy_users_dir() {
  local caddy_conf_dir="/etc/caddy/mthan-users"
  local caddyfile="/etc/caddy/Caddyfile"
  local import_line="import /etc/caddy/mthan-users/*"

  echo "Configuring Caddy mthan-users directory: ${caddy_conf_dir}"
  mkdir -p "${caddy_conf_dir}"

  # Migrate files from legacy /etc/caddy/Caddyfile.d/mthan-users if exists
  if [[ -d "/etc/caddy/Caddyfile.d/mthan-users" ]]; then
    cp -rn /etc/caddy/Caddyfile.d/mthan-users/* "${caddy_conf_dir}/" 2>/dev/null || true
  fi

  if [[ ! -f "${caddyfile}" ]]; then
    mkdir -p "/etc/caddy"
    echo "${import_line}" > "${caddyfile}"
  else
    if grep -qF "import /etc/caddy/Caddyfile.d/mthan-users/*" "${caddyfile}"; then
      sed -i 's|import /etc/caddy/Caddyfile.d/mthan-users/\*|import /etc/caddy/mthan-users/\*|g' "${caddyfile}"
    fi
    if ! grep -qF "${import_line}" "${caddyfile}"; then
      echo -e "\n${import_line}" >> "${caddyfile}"
    fi
  fi

  if command -v caddy >/dev/null 2>&1; then
    caddy reload --config "${caddyfile}" 2>/dev/null || systemctl reload caddy 2>/dev/null || true
  fi
}

configure_home_mode() {
  echo "Configuring user home permissions (HOME_MODE 0711)..."
  if [[ -f /etc/login.defs ]]; then
    if grep -q "^HOME_MODE" /etc/login.defs; then
      sed -i 's/^HOME_MODE.*/HOME_MODE\t0711/' /etc/login.defs
    else
      echo -e "\nHOME_MODE\t0711" >> /etc/login.defs
    fi
  fi

  for home_dir in /home/*; do
    if [[ -d "${home_dir}" ]]; then
      chmod 711 "${home_dir}" 2>/dev/null || true
      if [[ -d "${home_dir}/htdocs" ]]; then
        chmod 755 "${home_dir}/htdocs" 2>/dev/null || true
      fi
    fi
  done
}

configure_root_directories() {
  echo "Configuring root directories (htdocs, backup, logs, data, config)..."
  local root_home="/root"
  for dir in htdocs backup logs data config; do
    mkdir -p "${root_home}/${dir}"
    chmod 755 "${root_home}/${dir}" 2>/dev/null || true
  done
}

configure_system_dirs() {
  configure_home_mode || return 1
  configure_root_directories || return 1
  STEP_NOTE="HOME_MODE 0711, /root dirs"
  return 0
}

download_binary() {
  local name="$1"
  local url="$2"
  local install_path="$3"
  local tmp_file
  tmp_file="$(mktemp)"

  echo "Downloading ${name} from ${url}"

  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "${url}" -o "${tmp_file}" || { rm -f "${tmp_file}"; return 1; }
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "${tmp_file}" "${url}" || { rm -f "${tmp_file}"; return 1; }
  else
    echo "missing required command: curl or wget" >&2
    rm -f "${tmp_file}"
    STEP_NOTE="missing curl/wget"
    return 1
  fi

  install -m 0755 "${tmp_file}" "${install_path}" || { rm -f "${tmp_file}"; return 1; }
  rm -f "${tmp_file}"
}

download_binaries() {
  download_binary "${APP_NAME}" "${BINARY_URL}" "${INSTALL_PATH}" || return 1
  download_binary "${CTL_NAME}" "${CTL_BINARY_URL}" "${CTL_INSTALL_PATH}" || return 1
}

install_binaries() {
  if [[ "${REINSTALL}" == "1" ]]; then
    cleanup_old_install
  fi
  download_binaries || return 1
  STEP_NOTE="${APP_NAME}, ${CTL_NAME}"
  return 0
}

setup_podman_host() {
  "${CTL_INSTALL_PATH}" podman-setup || return 1
  STEP_NOTE="host & rootless configured"
  return 0
}

create_service() {
  cat >"${SERVICE_FILE}" <<EOF
[Unit]
Description=MThan VPS service for %I
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=%I
ExecStart=${INSTALL_PATH}
Restart=on-failure
RestartSec=3
Environment=APP_ENV=production
EnvironmentFile=-/etc/${SERVICE_NAME}/%i.env

[Install]
WantedBy=multi-user.target
EOF
}

write_service_env() {
  local env_file="/etc/${SERVICE_NAME}/root.env"

  mkdir -p "/etc/${SERVICE_NAME}"

  cat >"${env_file}" <<EOF
APP_ADDR=${ROOT_ADDR}
EOF
}

start_service() {
  systemctl daemon-reload || return 1
  write_service_env || return 1
  ROOT_SERVICE_UNIT="${SERVICE_NAME}@root.service"
  systemctl enable "${ROOT_SERVICE_UNIT}" || return 1
  if [[ "${REINSTALL}" == "1" ]]; then
    systemctl restart "${ROOT_SERVICE_UNIT}" || return 1
  else
    systemctl start "${ROOT_SERVICE_UNIT}" || return 1
  fi
}

setup_service() {
  create_service || return 1
  start_service || return 1
  STEP_NOTE="${ROOT_SERVICE_UNIT} active"
  return 0
}

resolve_root_url() {
  local port
  port=$(echo "${ROOT_ADDR}" | sed 's/.*://')

  local ip=""
  # Try to fetch public IP (with timeout to prevent hanging)
  if command -v curl >/dev/null 2>&1; then
    ip=$(curl -fsSL --connect-timeout 2 https://ipinfo.io/ip 2>/dev/null || true)
  elif command -v wget >/dev/null 2>&1; then
    ip=$(wget -qO- --timeout=2 https://ipinfo.io/ip 2>/dev/null || true)
  fi

  # Fallback to local IP if public IP failed
  if [[ -z "${ip}" ]]; then
    if command -v hostname >/dev/null 2>&1; then
      ip=$(hostname -I | awk '{print $1}' || true)
    fi
  fi

  # Ultimate fallback
  if [[ -z "${ip}" ]]; then
    ip="<YOUR_SERVER_IP>"
  fi

  echo "http://${ip}:${port}"
}

cleanup_old_install() {
  echo "Cleaning up old installation..."

  # Stop and disable legacy vps@*.service instances if any
  local legacy_units
  legacy_units=$(
    systemctl list-units --type=service --all --plain --no-legend --no-pager "vps@*.service" 2>/dev/null | awk '{print $1}' | grep -E "^vps@[^.]+\\.service$"
  ) || true
  for unit in ${legacy_units}; do
    if [[ -n "${unit}" ]]; then
      echo "Stopping legacy service: ${unit}"
      systemctl stop "${unit}" || true
      systemctl disable "${unit}" || true
    fi
  done

  # For mthan-vps: ONLY stop root service for update. DO NOT stop or disable user services!
  echo "Stopping root service for reinstallation..."
  systemctl stop "${SERVICE_NAME}@root.service" 2>/dev/null || true

  # Clean up service files
  rm -f "/etc/systemd/system/${SERVICE_NAME}@.service"
  rm -f "/etc/systemd/system/vps@.service"

  # Clean up binaries
  rm -f "/usr/local/bin/vps"
  rm -f "${INSTALL_PATH}"
  rm -f "${CTL_INSTALL_PATH}"

  systemctl daemon-reload || true
}

main() {
  parse_args "$@"

  require_root
  require_command install
  require_command mktemp
  require_command systemctl

  : >"${LOG_FILE}"

  register_step "Runtime library (libcrypt)" install_libcrypt
  register_step "Git" install_git
  register_step "Caddy web server" install_caddy
  register_step "Docker" install_docker
  register_step "Podman & rootless dependencies" install_podman
  register_step "rclone" install_rclone
  register_step "System directories & permissions" configure_system_dirs
  register_step "MThan VPS binaries" install_binaries
  register_step "Podman host & rootless setup" setup_podman_host
  register_step "Systemd service (mthan-vps@root)" setup_service

  run_steps

  local root_url
  root_url=$(resolve_root_url)

  printf '\n%s%s installed successfully%s\n' "${C_GREEN}${C_BOLD}" "${SERVICE_NAME}" "${C_RESET}"
  printf '  Binary:                %s\n' "${INSTALL_PATH}"
  printf '  Control binary:        %s\n' "${CTL_INSTALL_PATH}"
  printf '  Service template:      %s\n' "${SERVICE_FILE}"
  printf '  Root service instance: %s\n' "${ROOT_SERVICE_UNIT}"
  printf '  Root service URL:      %s\n' "${root_url}"
  printf '  Install log:           %s\n' "${LOG_FILE}"
}

main "$@"
