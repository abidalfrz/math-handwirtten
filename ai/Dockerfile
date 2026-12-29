FROM python:3.11-slim
WORKDIR /app

RUN pip install --no-cache-dir \
    --index-url https://download.pytorch.org/whl/cpu \
    torch torchvision 
    
COPY ai/requirements.txt ./ai/requirements.txt
RUN grep -vE '^(torch|torchvision)' ai/requirements.txt > /tmp/req.txt \
    && pip install --no-cache-dir -r /tmp/req.txt

COPY ai/ ./ai/

EXPOSE 8000
CMD ["uvicorn", "ai.main:app", "--host", "0.0.0.0", "--port", "8000"]