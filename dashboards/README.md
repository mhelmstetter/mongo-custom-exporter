# Grafana Dashboard Export

## How to Export Your Dashboard

To save your current dashboard configuration:

1. **Open Grafana** at http://localhost:3000
2. **Navigate** to your MongoDB Connections dashboard
3. Click the **Settings** icon (⚙️) in the top right corner
4. Select **JSON Model** from the left sidebar
5. Click **Copy to Clipboard**
6. Save the JSON to `mongodb-connections.json` in this directory

## Alternative: Using the Grafana API

You can also export the dashboard using the Grafana API:

```bash
# First, get the dashboard UID by searching
curl -s "http://admin:admin@localhost:3000/api/search?type=dash-db" | \
  python3 -m json.tool

# Then export the dashboard (replace DASHBOARD_UID with actual UID)
curl -s "http://admin:admin@localhost:3000/api/dashboards/uid/DASHBOARD_UID" | \
  python3 -m json.tool > mongodb-connections.json
```

Note: Replace `admin:admin` with your actual Grafana credentials if different.

## What to Do Next

Once you have `mongodb-connections.json` in this directory, you can:
- Version control it with git
- Share it with team members
- Use it to quickly set up dashboards on other Grafana instances
