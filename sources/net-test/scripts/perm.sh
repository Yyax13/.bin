set -e

sudo chown root:root $1
sudo chmod 755 $1
sudo setcap cap_net_raw+ep $1