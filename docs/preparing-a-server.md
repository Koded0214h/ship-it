# Preparing a fresh Ubuntu VPS for Ship

This takes a brand-new Ubuntu 22.04 or 24.04 server from first login to the point where `ship connect` and `ship doctor` work. Ship expects Docker Engine with the Compose v2 plugin and an SSH user that can run `docker` without `sudo`; it does not install them for you.

Run the remote commands as `root` for the first two sections, then as the non-root user.

## 1. Log in with an SSH key

Add your public key to the provider's "SSH keys" option when creating the VPS, or paste it into `~/.ssh/authorized_keys` on the server. Then connect:

```sh
ssh -i ~/.ssh/id_ed25519 root@SERVER_IP
```

If the provider disables root login, use its default sudo user and prefix the commands below with `sudo`.

## 2. Create a non-root user with sudo

```sh
adduser shipuser
usermod -aG sudo shipuser
mkdir -p /home/shipuser/.ssh
cp ~/.ssh/authorized_keys /home/shipuser/.ssh/authorized_keys
chown -R shipuser:shipuser /home/shipuser/.ssh
chmod 700 /home/shipuser/.ssh
chmod 600 /home/shipuser/.ssh/authorized_keys
exit
```

Verify the new login and sudo access:

```sh
ssh shipuser@SERVER_IP
sudo -v
```

## 3. Install Docker Engine and the Compose plugin

The exact commands for your Ubuntu release are in the [official Docker install guide](https://docs.docker.com/engine/install/ubuntu/). The short version for Ubuntu 22.04/24.04 is:

```sh
sudo apt update
sudo apt install -y ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

## 4. Let the user run Docker without sudo

```sh
sudo usermod -aG docker $USER
exit
```

Log in again so the new group takes effect, then check Compose:

```sh
ssh shipuser@SERVER_IP
docker compose version
```

## 5. Open ports 22 and 80

Allow SSH and HTTP, then confirm the rules (also open port 22 in your provider's cloud firewall/security group if it has one):

```sh
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw status
```

If UFW is not active yet, run `sudo ufw enable` after allowing SSH.

## 6. Verify from your machine

Back on your laptop, with the server in `.ship/config.yaml`:

```sh
ship connect           # confirms SSH and records the verified host key
ship doctor            # checks config, SSH, Docker, Compose, disk, DNS and the app
```

If `doctor` reports a missing tool or a closed port, revisit the step above before deploying. Continue with [Getting Started](getting-started.md).
