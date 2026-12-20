declare function SwaggerUIBundle(options: object): unknown;
SwaggerUIBundle({
  dom_id: "#swagger-ui",
  url: document.querySelector("main")!.dataset.file,
  validatorUrl: null,
  supportedSubmitMethods: [],
});
