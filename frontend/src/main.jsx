import React from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

function App() {
  return (
    <main>
      <p className="eyebrow">FraudShield · Phase 1</p>
      <h1>Fraud detection, built with care.</h1>
      <p className="description">
        The application foundation is ready. Transaction monitoring and fraud
        prediction will be introduced in a later phase.
      </p>
      <span className="status"><span aria-hidden="true" /> Platform online</span>
    </main>
  );
}

createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
