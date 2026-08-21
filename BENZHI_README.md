# Beaconline Publish Control

Beaconline coordinates approved public-information content for a fleet of displays.

Run locally with:

    go run ./cmd/beaconline -data-dir ./data

The service stores audiences, displays, content, publication runs, deliveries, and audit events in a local JSON file. A run is created as a draft, submitted for review, approved, and then published to online displays in its audience.

Build the container with:

    ./build_benzhi_docker.sh linux/arm64
