#!/bin/bash

echo "IP local:"
ipconfig getifaddr en0

echo "Todas las interfaces:"
ifconfig | grep "inet " | grep -v 127.0.0.1

echo "IP pública:"
curl -s ifconfig.me
echo ""
