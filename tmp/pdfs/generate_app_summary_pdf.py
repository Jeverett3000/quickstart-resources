from pathlib import Path

from reportlab.lib.pagesizes import letter
from reportlab.pdfbase.pdfmetrics import stringWidth
from reportlab.pdfgen import canvas

OUTPUT_PATH = Path('/Users/everett/quickstart-resources/output/pdf/app-summary-quickstart-resources.pdf')

PAGE_WIDTH, PAGE_HEIGHT = letter
MARGIN = 42
CONTENT_WIDTH = PAGE_WIDTH - (2 * MARGIN)

TITLE_SIZE = 16
HEADING_SIZE = 11
BODY_SIZE = 9
LINE_GAP = 2
SECTION_GAP = 8


def wrap_text(text: str, font: str, size: int, width: float) -> list[str]:
    words = text.split()
    if not words:
        return ['']

    lines: list[str] = []
    current = words[0]
    for word in words[1:]:
        trial = f"{current} {word}"
        if stringWidth(trial, font, size) <= width:
            current = trial
        else:
            lines.append(current)
            current = word
    lines.append(current)
    return lines


def draw_heading(c: canvas.Canvas, y: float, text: str) -> float:
    c.setFont('Helvetica-Bold', HEADING_SIZE)
    c.drawString(MARGIN, y, text)
    return y - (HEADING_SIZE + LINE_GAP)


def draw_paragraph(c: canvas.Canvas, y: float, text: str) -> float:
    c.setFont('Helvetica', BODY_SIZE)
    for line in wrap_text(text, 'Helvetica', BODY_SIZE, CONTENT_WIDTH):
        c.drawString(MARGIN, y, line)
        y -= BODY_SIZE + LINE_GAP
    return y


def draw_bullets(c: canvas.Canvas, y: float, items: list[str], indent: float = 10) -> float:
    c.setFont('Helvetica', BODY_SIZE)
    bullet_width = stringWidth('- ', 'Helvetica', BODY_SIZE)
    text_width = CONTENT_WIDTH - indent - bullet_width

    for item in items:
        lines = wrap_text(item, 'Helvetica', BODY_SIZE, text_width)
        c.drawString(MARGIN + indent, y, '- ' + lines[0])
        y -= BODY_SIZE + LINE_GAP
        for line in lines[1:]:
            c.drawString(MARGIN + indent + bullet_width, y, line)
            y -= BODY_SIZE + LINE_GAP
    return y


def build_pdf() -> Path:
    OUTPUT_PATH.parent.mkdir(parents=True, exist_ok=True)

    c = canvas.Canvas(str(OUTPUT_PATH), pagesize=letter)
    y = PAGE_HEIGHT - MARGIN

    c.setFont('Helvetica-Bold', TITLE_SIZE)
    c.drawString(MARGIN, y, 'App Summary: Quickstart Resources')
    y -= TITLE_SIZE + 8

    y = draw_heading(c, y, 'What it is')
    y = draw_paragraph(
        c,
        y,
        'A repository of Model Context Protocol quickstart examples, including weather servers and '
        'LLM-powered MCP clients in Python, TypeScript, Go, and Rust. It demonstrates tool calling over '
        'stdio and includes smoke tests for startup and protocol-level connectivity.',
    )
    y -= SECTION_GAP

    y = draw_heading(c, y, 'Who it is for')
    y = draw_bullets(
        c,
        y,
        [
            'Primary persona: developers learning MCP server/client patterns and cross-language implementations.',
            'Product-level target audience detail: Not found in repo.',
        ],
    )
    y -= SECTION_GAP

    y = draw_heading(c, y, 'What it does')
    y = draw_bullets(
        c,
        y,
        [
            'Ships weather MCP servers in Python, TypeScript, Go, and Rust.',
            'Registers forecast and alert tools (`get_forecast` and `get_alerts` or hyphen variants).',
            'Serves MCP over stdio transport for local process-to-process integration.',
            'Calls the U.S. National Weather Service API (`https://api.weather.gov`) for live data.',
            'Includes CLI MCP clients that connect to a server, list tools, and broker tool calls with Claude.',
            'Supports environment-based Anthropic API keys and graceful behavior when keys are missing.',
            'Provides smoke tests plus mock/test MCP helpers to validate clients and servers without external model calls.',
        ],
    )
    y -= SECTION_GAP

    y = draw_heading(c, y, 'How it works (repo-evidence architecture)')
    y = draw_bullets(
        c,
        y,
        [
            'Client layer (`mcp-client-*`): starts server process, opens MCP session, lists tools, and sends user query plus tool schemas to Anthropic.',
            'Server layer (`weather-server-*`): handles tool requests, calls NWS endpoints, and formats forecast/alert results.',
            'External services: Anthropic API (reasoning/tool selection) and NWS API (weather source).',
            'Data flow: User query -> client -> Claude tool decision -> MCP tool call -> weather server -> NWS API -> tool result -> Claude final answer -> terminal output.',
        ],
    )
    y -= SECTION_GAP

    y = draw_heading(c, y, 'How to run (minimal)')
    y = draw_bullets(
        c,
        y,
        [
            'From repo root, ensure prerequisites: Python 3.10+, Node.js 16+, Rust, and `uv` (per `tests/README.md`).',
            'Start weather server (example): `uv --directory weather-server-python run weather.py`.',
            'In another terminal, set key: `export ANTHROPIC_API_KEY=your-key`.',
            'Run client: `uv --directory mcp-client-python run client.py weather-server-python/weather.py`.',
            'Optionally validate setup with `./tests/smoke-test.sh`.',
        ],
    )

    if y < MARGIN:
        raise RuntimeError('Content overflowed the single page layout.')

    c.showPage()
    c.save()
    return OUTPUT_PATH


if __name__ == '__main__':
    output = build_pdf()
    print(output)
