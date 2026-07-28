FROM python:3.11-slim

# Prevents Python from writing .pyc files and buffers output directly to terminal
ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

WORKDIR /app

# Install dependencies first (this layer is cached unless requirements.txt changes,
# so rebuilds are fast when you only edit your scripts)
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy the rest of the project in
COPY . .

# JupyterLab port and Streamlit port, both exposed for later steps
EXPOSE 8888
EXPOSE 8501

# Default command: start JupyterLab with no token so it's easy to open in a browser.
# (Fine for local learning use; don't do this on a public server.)
CMD ["jupyter", "lab", "--ip=0.0.0.0", "--port=8888", "--no-browser", "--allow-root", "--NotebookApp.token=''"]
