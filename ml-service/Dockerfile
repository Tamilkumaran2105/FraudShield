FROM python:3.12-slim

WORKDIR /app
COPY ml-service/requirements.txt .
RUN pip install --no-cache-dir --require-hashes -r requirements.txt
COPY ml-service/app ./app
COPY ml-service/inference ./inference
COPY ml-service/models ./models
COPY ml-service/training ./training

EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
