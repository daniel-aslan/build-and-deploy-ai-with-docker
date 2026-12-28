"""
Simple Chat Application using Docker Model Runner (DMR)
"""

from flask import Flask, render_template, request, jsonify
import requests

app = Flask(__name__)

#DMR_BASE = "http://model-runner.docker.internal/v1"
DMR_BASE = "http://host.docker.internal:12434/v1"

def get_model():
    """Get first available model from DMR."""
    try:
        response = requests.get(f"{DMR_BASE}/models", timeout=5)
        models = response.json().get("data", [])
        return models[0]["id"] if models else None
    except:
        return None


@app.route("/")
def home():
    model = get_model() or "No model available"
    return render_template("index.html", model_name=model)


@app.route("/chat", methods=["POST"])
def chat():
    user_message = request.json.get("message", "")
    if not user_message:
        return jsonify({"error": "No message provided"}), 400

    model = get_model()
    if not model:
        return jsonify({"error": "No model available"}), 503

    try:
        response = requests.post(
            f"{DMR_BASE}/chat/completions",
            json={
                "model": model,
                "messages": [
                    {"role": "system", "content": "You are a helpful assistant."},
                    {"role": "user", "content": user_message}
                ],
                "max_tokens": 500
            },
            timeout=60
        )
        response.raise_for_status()
        result = response.json()
        return jsonify({"response": result["choices"][0]["message"]["content"]})

    except requests.exceptions.ConnectionError:
        return jsonify({"error": "Cannot connect to Docker Model Runner."}), 503
    except Exception as e:
        return jsonify({"error": str(e)}), 500


if __name__ == "__main__":
    print(f"Chat app starting - model will be auto-detected from DMR")
    app.run(host="0.0.0.0", port=3001)
