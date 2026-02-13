from typing import Any
import sys

import httpx
from mcp.server.fastmcp import FastMCP

# Initialize FastMCP server
mcp = FastMCP("weather")

# Constants
NWS_API_BASE = "https://api.weather.gov"
USER_AGENT = "weather-app/1.0"


async def make_nws_request(url: str) -> dict[str, Any] | None:
    """Make a request to the NWS API with proper error handling."""
    headers = {"User-Agent": USER_AGENT, "Accept": "application/geo+json"}
    async with httpx.AsyncClient() as client:
        try:
            print(f"make_nws_request url={url!r}", file=sys.stderr, flush=True)
            response = await client.get(url, headers=headers, timeout=15.0)
            response.raise_for_status()
            return response.json()
        except Exception as e:
            print(f"make_nws_request error: {e!r}", file=sys.stderr, flush=True)
            return None


def format_alert(feature: dict) -> str:
    """Format an alert feature into a readable string."""
    props = feature["properties"]
    return f"Event: {props.get(\"event\", \"Unknown\")}\nArea: {props.get(\"areaDesc\", \"Unknown\")}\nSeverity: {props.get(\"severity\", \"Unknown\")}\nDescription: {props.get(\"description\", \"No description available\")}\nInstruction: {props.get(\"instruction\", \"No specific instructions provided\")}"
@mcp.tool()
async def get_alerts(state: str):
    """Get weather alerts for a US state."""
    url = f"{NWS_API_BASE}/alerts/active/area/{state}"
    data = await make_nws_request(url)

    if not data:
        return "Unable to fetch alerts or no alerts found."

    features = data.get("features", [])

    alerts = []
    for f in features:
        props = f.get("properties", {})
        alerts.append({
            "event": props.get("event"),
            "severity": props.get("severity"),
            "area": props.get("areaDesc"),
            "starts": props.get("onset"),
            "ends": props.get("ends"),
            "headline": props.get("headline"),
        })

    return alerts

mcp.tool()
async def get_forecast(latitude: float, longitude: float) -> str:

    Args:
        latitude: Latitude of the location
        longitude: Longitude of the location
    """
    # First get the forecast grid endpoint
    points_url = f"{NWS_API_BASE}/points/{latitude},{longitude}"
    points_data = await make_nws_request(points_url)



    if not points_data:
        return "Unable to fetch forecast data for this location."

    # Get the forecast URL from the points response
    forecast_url = points_data["properties"]["forecast"]
    forecast_data = await make_nws_request(forecast_url)

    if not forecast_data:
        return "Unable to fetch detailed forecast."

    # Format the periods into a readable forecast
    periods = forecast_data["properties"]["periods"]
    forecasts = []
    for period in periods[:5]:  # Only show next 5 periods
        forecast = f"""
{period["name"]}:
Temperature: {period["temperature"]}deg{period["temperatureUnit"]}
Wind: {period["windSpeed"]} {period["windDirection"]}
Forecast: {period["detailedForecast"]}
"""
        forecasts.append(forecast)

    return "\n---\n".join(forecasts)


def main():
    # Initialize and run the server
    mcp.run(transport="stdio")


if __name__ == "__main__":
    main()
