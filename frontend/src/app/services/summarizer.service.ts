import { Injectable, PLATFORM_ID, Inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { tap } from 'rxjs/operators';
import { ChatMessage, SummaryResponse, SummaryStyle } from '../models/summary.model';
import { environment } from '../../environments/environment';

@Injectable({ providedIn: 'root' })
export class SummarizerService {

  private apiUrl = environment.apiUrl;

  constructor(
    private http: HttpClient,
    @Inject(PLATFORM_ID) private platformId: object,
  ) {}

  summarize(file: File, style: SummaryStyle): Observable<SummaryResponse> {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('style', style);
    return this.http.post<SummaryResponse>(`${this.apiUrl}/summarize`, formData).pipe(
      tap({ error: err => console.error('[SummarizerService] summarize failed:', err) }),
    );
  }

  summarizeStream(file: File, style: SummaryStyle): Observable<string> {
    return new Observable<string>(subscriber => {
      // Skip streaming during SSR — the browser will hydrate and stream normally.
      if (!isPlatformBrowser(this.platformId)) {
        subscriber.complete();
        return;
      }

      const formData = new FormData();
      formData.append('file', file);
      formData.append('style', style);

      const controller = new AbortController();

      fetch(`${this.apiUrl}/summarize-stream`, {
        method: 'POST',
        body: formData,
        signal: controller.signal,
      })
        .then(async response => {
          if (!response.ok) {
            const err = await response.json().catch(() => ({ detail: 'Server error' }));
            subscriber.error(err);
            return;
          }

          const reader = response.body!.getReader();
          const decoder = new TextDecoder();
          let buffer = '';

          while (true) {
            const { done, value } = await reader.read();
            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop()!; // retain incomplete trailing line

            for (const line of lines) {
              if (!line.startsWith('data: ')) continue;
              const payload = line.slice(6).trim();
              if (payload === '[DONE]') { subscriber.complete(); return; }
              try {
                const parsed = JSON.parse(payload);
                if (parsed.error) { subscriber.error(parsed); return; }
                if (parsed.text) subscriber.next(parsed.text);
              } catch { /* skip malformed chunk */ }
            }
          }
          subscriber.complete();
        })
        .catch(err => {
          if (err.name !== 'AbortError') subscriber.error(err);
        });

      return () => controller.abort();
    });
  }

  chatStream(file: File, question: string, history: ChatMessage[]): Observable<string> {
    return new Observable<string>(subscriber => {
      if (!isPlatformBrowser(this.platformId)) {
        subscriber.complete();
        return;
      }

      const formData = new FormData();
      formData.append('file', file);
      formData.append('question', question);
      formData.append('history', JSON.stringify(history));

      const controller = new AbortController();

      fetch(`${this.apiUrl}/chat-stream`, {
        method: 'POST',
        body: formData,
        signal: controller.signal,
      })
        .then(async response => {
          if (!response.ok) {
            const err = await response.json().catch(() => ({ detail: 'Server error' }));
            subscriber.error(err);
            return;
          }

          const reader = response.body!.getReader();
          const decoder = new TextDecoder();
          let buffer = '';

          while (true) {
            const { done, value } = await reader.read();
            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop()!;

            for (const line of lines) {
              if (!line.startsWith('data: ')) continue;
              const payload = line.slice(6).trim();
              if (payload === '[DONE]') { subscriber.complete(); return; }
              try {
                const parsed = JSON.parse(payload);
                if (parsed.error) { subscriber.error(parsed); return; }
                if (parsed.text) subscriber.next(parsed.text);
              } catch { /* skip malformed chunk */ }
            }
          }
          subscriber.complete();
        })
        .catch(err => {
          if (err.name !== 'AbortError') subscriber.error(err);
        });

      return () => controller.abort();
    });
  }

  askQuestion(filename: string, question: string, history: ChatMessage[]): Observable<string> {
    return new Observable<string>(subscriber => {
      if (!isPlatformBrowser(this.platformId)) {
        subscriber.complete();
        return;
      }

      const controller = new AbortController();

      fetch(`${this.apiUrl}/ask`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ filename, question, history }),
        signal: controller.signal,
      })
        .then(async response => {
          if (!response.ok) {
            const err = await response.json().catch(() => ({ detail: 'Server error' }));
            subscriber.error(err);
            return;
          }

          const reader = response.body!.getReader();
          const decoder = new TextDecoder();
          let buffer = '';

          while (true) {
            const { done, value } = await reader.read();
            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop()!;

            for (const line of lines) {
              if (!line.startsWith('data: ')) continue;
              const payload = line.slice(6).trim();
              if (payload === '[DONE]') { subscriber.complete(); return; }
              try {
                const parsed = JSON.parse(payload);
                if (parsed.error) { subscriber.error(parsed); return; }
                if (parsed.text) subscriber.next(parsed.text);
              } catch { /* skip malformed chunk */ }
            }
          }
          subscriber.complete();
        })
        .catch(err => {
          if (err.name !== 'AbortError') subscriber.error(err);
        });

      return () => controller.abort();
    });
  }

  healthCheck(): Observable<{ status: string }> {
    return this.http.get<{ status: string }>(`${this.apiUrl}/health`).pipe(
      tap({ error: err => console.error('[SummarizerService] health check failed:', err) }),
    );
  }
}
