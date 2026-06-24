import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { tap } from 'rxjs/operators';
import { SummaryResponse, SummaryStyle } from '../models/summary.model';
import { environment } from '../../environments/environment';

@Injectable({
  providedIn: 'root'  // single shared instance across the whole app
})
export class SummarizerService {

  private apiUrl = environment.apiUrl;

  constructor(private http: HttpClient) {}

  summarize(file: File, style: SummaryStyle): Observable<SummaryResponse> {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('style', style);

    console.log(`[SummarizerService] Sending summarize request: filename=${file.name} style=${style}`);

    return this.http.post<SummaryResponse>(`${this.apiUrl}/summarize`, formData).pipe(
      tap({
        next: response => console.log('[SummarizerService] Received summarize response:', response),
        error: error => console.error('[SummarizerService] Summarize request failed:', error)
      })
    );
  }

  healthCheck(): Observable<{ status: string }> {
    console.log('[SummarizerService] Sending health check request');
    return this.http.get<{ status: string }>(`${this.apiUrl}/health`).pipe(
      tap({
        next: response => console.log('[SummarizerService] Health check response:', response),
        error: error => console.error('[SummarizerService] Health check failed:', error)
      })
    );
  }
}
