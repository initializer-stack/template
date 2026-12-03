package app;

import org.jspecify.annotations.Nullable;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.HttpEntity;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.test.web.servlet.client.RestTestClient;

public class ApiTestClient {

	private final RestTestClient client;

	public ApiTestClient(RestTestClient client) {
		this.client = client;
	}

	public <T> ResponseEntity<T> exchange(String url, HttpMethod method, @Nullable HttpEntity<?> request,
			Class<T> responseType, Object... uriVariables) {
		return exchange(url, method, request, ParameterizedTypeReference.forType(responseType), uriVariables);
	}

	public <T> ResponseEntity<T> exchange(String url, HttpMethod method, @Nullable HttpEntity<?> request,
			ParameterizedTypeReference<T> responseType, Object... uriVariables) {
		var spec = this.client.method(method).uri(url, uriVariables);
		if (request != null) {
			spec.headers((headers) -> headers.putAll(request.getHeaders()));
			if (request.getBody() != null) {
				spec.body(request.getBody());
			}
		}
		var result = spec.exchange().returnResult(responseType);
		return ResponseEntity.status(result.getStatus())
			.headers(result.getResponseHeaders())
			.body(result.getResponseBody());
	}

}
