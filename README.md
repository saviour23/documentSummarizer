# Document Summarizer

A simple AI-powered document summarizer built with **Amazon Bedrock** (Nova Micro) on AWS.

Built as part of my public AI learning journey. 🚀

## Features
- Paste any text and get an instant AI summary
- 3 summary styles: Brief, Bullet points, Detailed
- Powered by Amazon Nova Micro (extremely low cost)

## Setup

1. Clone the repo:
   ```bash
   git clone https://github.com/saviour23/documentSummarizer.git
   cd documentSummarizer
   ```

2. Install dependencies:
   ```bash
   pip install -r requirements.txt
   ```

3. Configure AWS credentials:
   ```bash
   aws configure
   # Region: ap-southeast-2
   ```

4. Run:
   ```bash
   python summarizer.py
   ```

## Cost
Uses Amazon Nova Micro on AWS Bedrock — approximately **$0.035 per 1M input tokens**.
Summarizing a 10-page document costs less than $0.001.

## Author
Learning AI in public — follow my journey on [LinkedIn](https://www.linkedin.com/in/YOUR_PROFILE)
