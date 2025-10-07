set -e

echo "Building binary..."

go build -ldflags="-s -w" -o $1 .

ls -lh $1 > /dev/null
if [ $? -ne 0 ]; then
    echo "Build failed."
    exit 1

fi

echo "Setting permissions..."

sudo chown root:root $1
sudo chmod 755 $1
sudo setcap cap_net_raw+ep $1

echo "Done."