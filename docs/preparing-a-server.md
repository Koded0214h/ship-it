# Preparing a Fresh Ubuntu VPS for Ship

This guide walks you through setting up a fresh Ubuntu 22.04/24.04 VPS so it's ready for `ship connect`. By the end, you'll have a secure server with Docker and Compose v2 installed.

## Prerequisites

- A fresh Ubuntu 22.04 or 24.04 VPS from any provider
- Your SSH public key (usually in `~/.ssh/id_rsa.pub` or `~/.ssh/id_ed25519.pub`)

## Step 1: Connect to Your Server

First, connect to your server as root using SSH:

```bash
ssh root@your_server_ip
```

Replace `your_server_ip` with your server's actual IP address.

## Step 2: Create a Non-Root User with Sudo

It's a security best practice to use a non-root user for daily operations.

1. Create a new user (replace `shipuser` with your preferred username):

```bash
adduser shipuser
```

2. Add the user to the `sudo` group:

```bash
usermod -aG sudo shipuser
```

3. Switch to the new user:

```bash
su - shipuser
```

## Step 3: Set Up SSH Key Authentication

1. Create a `.ssh` directory and set proper permissions:

```bash
mkdir -p ~/.ssh
chmod 700 ~/.ssh
```

2. Add your SSH public key to the `authorized_keys` file:

```bash
echo "your_ssh_public_key" >> ~/.ssh/authorized_keys
```

Replace `your_ssh_public_key` with the contents of your public key file.

3. Set proper permissions for the `authorized_keys` file:

```bash
chmod 600 ~/.ssh/authorized_keys
```

4. Test SSH login with your new user:

```bash
exit  # back to root
ssh shipuser@your_server_ip
```

## Step 4: Install Docker Engine

Follow the official Docker installation guide for Ubuntu:

[Install Docker Engine on Ubuntu](https://docs.docker.com/engine/install/ubuntu/)

### Quick Install Commands

Here's a summary of the commands from the official guide:

1. Update apt package index:

```bash
sudo apt update
```

2. Install prerequisites:

```bash
sudo apt install -y ca-certificates curl gnupg
```

3. Add Docker's official GPG key:

```bash
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg
```

4. Set up the stable repository:

```bash
echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
```

5. Install Docker Engine:

```bash
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

## Step 5: Add User to Docker Group

To run Docker commands without `sudo`, add your user to the `docker` group:

```bash
sudo usermod -aG docker shipuser
```

**Important:** You need to log out and log back in for this change to take effect.

```bash
exit  # log out
ssh shipuser@your_server_ip  # log back in
```

## Step 6: Configure Firewall

Open the necessary ports for SSH and web traffic:

```bash
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw enable
```

Press `y` when prompted to confirm.

## Step 7: Verify Docker and Compose

Check that Docker and Compose v2 are installed correctly:

```bash
docker compose version
```

You should see output like:

```
docker compose version 2.28.1
```

## Step 8: Test Ship Connection

Now your server is ready for Ship! Test the connection:

```bash
ship connect
```

Ship will test SSH and report your OS, architecture, disk, memory, Docker and Compose versions.

## Step 9: Run Ship Doctor

Finally, run `ship doctor` to verify everything is working:

```bash
ship doctor
```

If all checks pass, your server is ready for deployment!

## Troubleshooting

- If you get "permission denied" when running Docker commands, make sure you've logged out and back in after adding your user to the `docker` group.
- If `ship connect` fails, check your SSH connection and ensure the server's firewall allows port 22.
- If Docker commands fail, verify Docker is running with `sudo systemctl status docker`.