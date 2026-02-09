#!/bin/bash
# List all edge nodes - common workflow
set -e

echo "=== Listing all edge nodes ==="
edgectl node list

echo ""
echo "=== Nodes in us-west region ==="
edgectl node list --selector region=us-west

echo ""
echo "=== Node list as JSON ==="
edgectl node list --output json | head -30
