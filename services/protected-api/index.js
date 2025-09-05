// services/protected-api/index.js
const express = require('express');
const axios = require('axios');

const app = express();
const PORT = 8080;

// The URL for our rate limiter. 'rate-limiter-svc' is the name
// we will give our other service in Docker Compose.
const RATE_LIMITER_URL = 'http://rate-limiter-svc:8081/check';

app.get('/hello', async (req, res) => {
  try {
    const userId = req.query.userId;
    if (!userId) {
      return res.status(400).json({ message: 'userId query parameter is required' });
    }

    console.log(`[Protected API] Received request for user: ${userId}`);

    // **CRITICAL STEP**: Before processing, ask the rate limiter if it's okay.
    await axios.post(RATE_LIMITER_URL, { userId });

    console.log(`[Protected API] Request allowed for ${userId}. Responding.`);
    res.status(200).json({ message: `Hello ${userId}! 👋` });

  } catch (error) {
  // Log the actual, detailed error object from Axios
  console.error('[Protected API] Error calling rate limiter:', error);

  if (error.response && error.response.status === 429) {
    return res.status(429).json({ message: 'Too Many Requests' });
  }
  res.status(500).json({ message: 'Internal Server Error' });
}
});

app.listen(PORT, () => {
  console.log(`[Protected API] Server is running on port ${PORT}`);
});