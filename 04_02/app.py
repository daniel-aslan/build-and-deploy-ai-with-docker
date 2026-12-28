"""
Tech News Explorer - MCP Gateway Demo
"""

import asyncio
import json
import os
import re
import traceback
from html import escape
from flask import Flask, render_template, request, jsonify
from mcp.client.sse import sse_client
from mcp import ClientSession

app = Flask(__name__)
GATEWAY = os.getenv("MCP_GATEWAY_URL", "http://localhost:8811/sse")


async def mcp_call(tool_name, arguments):
    async with sse_client(GATEWAY) as (read, write):
        async with ClientSession(read, write) as session:
            await session.initialize()
            result = await session.call_tool(tool_name, arguments)
            return "\n".join(
                item.text if hasattr(item, "text") else str(item)
                for item in result.content
            )


def run(coro):
    loop = asyncio.new_event_loop()
    try:
        return loop.run_until_complete(coro)
    finally:
        loop.close()


@app.route("/")
def home():
    return render_template("index.html")


@app.route("/tools")
def tools():
    try:
        async def _list():
            async with sse_client(GATEWAY) as (read, write):
                async with ClientSession(read, write) as session:
                    await session.initialize()
                    result = await session.list_tools()
                    return [{"name": t.name, "description": t.description or ""} for t in result.tools]
        return jsonify(run(_list()))
    except Exception as e:
        traceback.print_exc()
        return jsonify({"error": str(e)}), 503


def format_stories(raw):
    try:
        stories = json.loads(raw)
        html = ""
        for i, s in enumerate(stories, 1):
            title = escape(s.get("title", "Untitled"))
            points = s.get("points", 0)
            author = escape(s.get("author", "unknown"))
            url = s.get("url", "")
            story_id = s.get("id", "")
            hn_url = f"https://news.ycombinator.com/item?id={story_id}"
            if url:
                title_link = f'<a href="{escape(url)}" target="_blank">{title}</a>'
            else:
                title_link = title
            html += f"<b>{i}.</b> {title_link}<br>"
            html += f"&nbsp;&nbsp;&nbsp;{points} points by {author} "
            html += f'| <a href="{hn_url}" target="_blank">comments</a><br><br>'
        return html
    except (json.JSONDecodeError, TypeError):
        return escape(raw)


def format_wiki(raw):
    try:
        data = json.loads(raw)
        title = escape(data.get("title", ""))
        summary = escape(data.get("summary", raw))
        wiki_url = f"https://en.wikipedia.org/wiki/{title.replace(' ', '_')}"
        return (f"<b>{title.upper()}</b> "
                f'(<a href="{wiki_url}" target="_blank">Wikipedia</a>)'
                f"<br><br>{summary}")
    except (json.JSONDecodeError, TypeError):
        return escape(raw)


@app.route("/top-stories", methods=["POST"])
def top_stories():
    try:
        content = run(mcp_call("get_stories", {"type": "top"}))
        return jsonify({"result": format_stories(content)})
    except Exception as e:
        traceback.print_exc()
        return jsonify({"error": str(e)}), 500


def format_search(raw):
    try:
        results = json.loads(raw)
        if isinstance(results, list):
            html = ""
            for i, r in enumerate(results, 1):
                title = escape(r.get("title", "Untitled"))
                url = r.get("url", r.get("href", ""))
                snippet = escape(r.get("snippet", r.get("body", r.get("description", ""))))
                if url:
                    title_link = f'<a href="{escape(url)}" target="_blank">{title}</a>'
                else:
                    title_link = title
                html += f"<b>{i}.</b> {title_link}<br>"
                if snippet:
                    html += f"&nbsp;&nbsp;&nbsp;{snippet}<br>"
                html += "<br>"
            return html
    except (json.JSONDecodeError, TypeError):
        pass
    return re.sub(
        r'(https?://[^\s<]+)',
        r'<a href="\1" target="_blank">\1</a>',
        escape(raw)
    )


@app.route("/search-news", methods=["POST"])
def search_news():
    data = request.json
    query = data.get("query", "")
    try:
        content = run(mcp_call(
            "search", {"query": query + " tech news"}
        ))
        return jsonify({"result": format_search(content)})
    except Exception as e:
        traceback.print_exc()
        return jsonify({"error": str(e)}), 500


@app.route("/wiki-lookup", methods=["POST"])
def wiki_lookup():
    data = request.json
    topic = data.get("topic", "")
    try:
        content = run(mcp_call("get_summary", {"title": topic}))
        return jsonify({"result": format_wiki(content)})
    except Exception as e:
        traceback.print_exc()
        return jsonify({"error": str(e)}), 500


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=3001)
