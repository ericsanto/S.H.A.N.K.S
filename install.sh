#!/bin/bash

### CLONA OU ATUALIZA O SHANKS ###
# Se ~/S.H.A.N.K.S não existe, clona o staging.
# Se já existe, deixa a pasta igual ao staging remoto sem perder nada:
# mudanças não commitadas vão para o stash e o commit atual fica num branch de backup.

SHANKS_USER="${SUDO_USER:-$USER}"
USER_HOME=$(getent passwd "$SHANKS_USER" | cut -d: -f6)
REPO_DIR="$USER_HOME/S.H.A.N.K.S"
REPO_URL="https://github.com/ericsanto/S.H.A.N.K.S.git"

if [ -z "$USER_HOME" ] || [ "$USER_HOME" = "/" ]; then
    echo "Erro: não encontrei a home do usuário $SHANKS_USER"
    exit 1
fi

git_user() { sudo -u "$SHANKS_USER" git -C "$REPO_DIR" "$@"; }

if [ -d "$REPO_DIR/.git" ]; then
    echo "SHANKS já existe em $REPO_DIR, atualizando para o staging"
    STAMP=$(date +%Y%m%d-%H%M%S)

    if [ -n "$(git_user status --porcelain)" ]; then
        git_user stash push -u -m "install.sh $STAMP"
        echo "Mudanças locais guardadas no stash (git stash list)"
    fi

    git_user branch "backup/install-$STAMP"
    echo "Commit atual guardado no branch backup/install-$STAMP"

    git_user fetch origin "+staging:refs/remotes/origin/staging" || exit 1
    git_user checkout -B staging origin/staging || exit 1
else
    echo "SHANKS não encontrado, clonando em $REPO_DIR"
    sudo -u "$SHANKS_USER" git clone --branch staging --single-branch "$REPO_URL" "$REPO_DIR" || exit 1
fi

cd "$REPO_DIR" || exit 1


source docker-configure.sh
source zerotier-configure.sh


source /etc/os-release

case "$ID" in
    garuda|arch|manjaro)
        pacman -Syu --noconfirm
        ;;
    ubuntu|debian|raspbian)
        apt-get update && apt-get upgrade -y
        ;;
    rhel)
        dnf upgrade -y
        ;;
    *)
        echo "Distribuição não suportada: $ID"
        exit 1
        ;;
esac

bin_directory="/usr/local/bin"

GROUP_NAME="shanks"

if getent group $GROUP_NAME > /dev/null 2>&1 ; then
    echo "Grupo shanks já existe"
else
    echo "Criando gupo $GROUP_NAME"

    groupadd $GROUP_NAME
    usermod -a -G $GROUP_NAME $SUDO_USER

    echo "Grupo $GROUP_NAME" criado com sucesso
fi

curl  https://raw.githubusercontent.com/ericsanto/S.H.A.N.K.S/staging/config-shanks-hosts.sh  -o config-hosts-shanks.sh && \
chmod +x config-hosts-shanks.sh && \
mv config-hosts-shanks.sh $bin_directory

chown -R root:root /usr/local/bin/config-hosts-shanks.sh

curl  https://raw.githubusercontent.com/ericsanto/S.H.A.N.K.S/staging/remove-config-hosts.sh  -o remove-config-hosts.sh && \
chmod +x remove-config-hosts.sh && \
mv remove-config-hosts.sh $bin_directory

chown -R root:root /usr/local/bin/remove-config-hosts.sh

### DOWNLAOD ZEROTIER ###
install_zerotier

SUDOERS_TEMP=$(mktemp)

printf '%s\n' \
    '%shanks ALL=(root) NOPASSWD: /usr/local/bin/config-hosts-shanks.sh, /usr/local/bin/remove-config-hosts.sh' \
    > "$SUDOERS_TEMP"

chmod 0440 "$SUDOERS_TEMP"

if visudo -cf "$SUDOERS_TEMP"; then
    install -o root -g root -m 0440 "$SUDOERS_TEMP" /etc/sudoers.d/shanks
else
    echo "Erro: regra sudoers inválida."
    rm -f "$SUDOERS_TEMP"
    exit 1
fi

rm -f "$SUDOERS_TEMP"

install_docker_based_arch
