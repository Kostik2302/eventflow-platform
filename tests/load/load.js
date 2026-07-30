import http from "k6/http";
import {check} from "k6";

export const options = {
  scenarios: {
    steady: {
      executor: "ramping-arrival-rate",
      startRate: 50,
      timeUnit: "1s",
      preAllocatedVUs: 50,
      maxVUs: 300,
      stages: [
        {target: 100, duration: "30s"},
        {target: 500, duration: "1m"},
        {target: 1000, duration: "1m"},
        {target: 0, duration: "15s"}
      ]
    }
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<500", "p(99)<1000"]
  }
};

const baseURL = __ENV.BASE_URL || "http://localhost:8080";
const types = ["page_view", "product_view", "add_to_cart", "checkout_started", "purchase"];

export default function () {
  const body = JSON.stringify({
    user_id: `user-${Math.floor(Math.random() * 10000)}`,
    type: types[Math.floor(Math.random() * types.length)],
    source: Math.random() > 0.4 ? "web" : "mobile",
    properties: {
      session_id: `session-${Math.floor(Math.random() * 50000)}`,
      value: Math.floor(Math.random() * 5000) / 100
    }
  });
  const response = http.post(`${baseURL}/api/v1/events`, body, {
    headers: {"Content-Type": "application/json"}
  });
  check(response, {"accepted": result => result.status === 202});
}
