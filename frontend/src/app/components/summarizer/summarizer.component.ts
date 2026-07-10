import { Component, OnInit, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DomSanitizer, SafeHtml } from '@angular/platform-browser';
import { SummarizerService } from '../../services/summarizer.service';
import { ChatMessage, SummaryStyle, StyleOption } from '../../models/summary.model';

@Component({
  selector: 'app-summarizer',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './summarizer.component.html',
  styleUrl: './summarizer.component.scss'
})
export class SummarizerComponent implements OnInit {

  // UI state — Angular watches these and updates the view automatically
  selectedFile: File | null = null;
  selectedStyle: SummaryStyle = 'brief';
  summary: string = '';
  filename: string = '';
  isLoading: boolean = false;
  errorMessage: string = '';
  backendOnline: boolean = false;
  isDragOver: boolean = false;

  chatMessages: ChatMessage[] = [];
  chatQuestion: string = '';
  isChatLoading: boolean = false;
  chatError: string = '';

  // RAG Q&A state
  ragMessages: ChatMessage[] = [];
  ragQuestion: string = '';
  isRagLoading: boolean = false;
  ragError: string = '';

  styleOptions: StyleOption[] = [
    { value: 'brief',    label: 'Brief',    description: '3-5 concise sentences' },
    { value: 'bullets',  label: 'Bullets',  description: 'Key points as a list' },
    { value: 'detailed', label: 'Detailed', description: '2-3 paragraph summary' }
  ];

  constructor(
    private summarizerService: SummarizerService,
    private cdr: ChangeDetectorRef,
    private sanitizer: DomSanitizer
  ) {}

  get formattedSummary(): SafeHtml {
    if (this.selectedStyle === 'bullets') {
      const items = this.summary
        .split('\n')
        .map(line => line.trim())
        .filter(line => line.startsWith('- '))
        .map(line => `<li>${this.escapeHtml(line.slice(2))}</li>`)
        .join('');
      return this.sanitizer.bypassSecurityTrustHtml(`<ul>${items}</ul>`);
    }
    return this.sanitizer.bypassSecurityTrustHtml(
      `<span style="white-space:pre-wrap">${this.escapeHtml(this.summary)}</span>`
    );
  }

  formatRagMessage(content: string): SafeHtml {
    const html = this.escapeHtml(content)
      .replace(/\n/g, '<br>')
      .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
    return this.sanitizer.bypassSecurityTrustHtml(html);
  }

  private escapeHtml(text: string): string {
    return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  // Runs once when component loads — checks if backend is alive
  ngOnInit(): void {
    this.checkBackendHealth();
  }

  checkBackendHealth(): void {
    this.summarizerService.healthCheck().subscribe({
      next: () => this.backendOnline = true,
      error: () => this.backendOnline = false
    });
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      this.setFile(input.files[0]);
    }
  }

  onDragOver(event: DragEvent): void {
    event.preventDefault();
    this.isDragOver = true;
  }

  onDragLeave(event: DragEvent): void {
    event.preventDefault();
    this.isDragOver = false;
  }

  onDrop(event: DragEvent): void {
    event.preventDefault();
    this.isDragOver = false;
    const files = event.dataTransfer?.files;
    if (files && files.length > 0) {
      this.setFile(files[0]);
    }
  }

  setFile(file: File): void {
    const isTxt = file.name.toLowerCase().endsWith('.txt');
    const isPdf = file.name.toLowerCase().endsWith('.pdf');

    if (!isTxt && !isPdf) {
      this.errorMessage = 'Only .txt and .pdf files are supported.';
      return;
    }

    const maxBytes = isPdf ? 5_242_880 : 1_048_576;
    const maxLabel = isPdf ? '5 MB' : '1 MB';
    if (file.size > maxBytes) {
      this.errorMessage = `File too large (${(file.size / 1_048_576).toFixed(1)} MB). Maximum size for ${isPdf ? 'PDF' : 'text'} files is ${maxLabel}.`;
      return;
    }

    this.selectedFile = file;
    this.errorMessage = '';
    this.summary = '';
  }

  onSubmit(): void {
    if (!this.selectedFile) return;

    this.isLoading = true;
    this.errorMessage = '';
    this.summary = '';
    this.filename = this.selectedFile.name;

    this.summarizerService.summarizeStream(this.selectedFile, this.selectedStyle).subscribe({
      next: (chunk: string) => {
        this.summary += chunk;
        this.cdr.detectChanges();
      },
      error: (err) => {
        console.error('[SummarizerComponent] stream error:', err);
        this.errorMessage = err?.detail || err?.error || 'Something went wrong. Is the backend running?';
        this.isLoading = false;
        this.cdr.detectChanges();
      },
      complete: () => {
        this.isLoading = false;
        this.cdr.detectChanges();
      },
    });
  }

  onReset(): void {
    this.selectedFile = null;
    this.summary = '';
    this.filename = '';
    this.errorMessage = '';
    this.selectedStyle = 'brief';
    this.chatMessages = [];
    this.chatQuestion = '';
    this.chatError = '';
    this.ragMessages = [];
    this.ragQuestion = '';
    this.ragError = '';
  }

  onSendQuestion(): void {
    if (!this.chatQuestion.trim() || !this.selectedFile || this.isChatLoading) return;

    const question = this.chatQuestion.trim();
    this.chatQuestion = '';
    this.chatError = '';

    // history = all completed turns before this question
    const history = [...this.chatMessages];
    this.chatMessages.push({ role: 'user', content: question });
    this.chatMessages.push({ role: 'assistant', content: '' });
    this.isChatLoading = true;

    this.summarizerService.chatStream(this.selectedFile, question, history).subscribe({
      next: (chunk: string) => {
        this.chatMessages[this.chatMessages.length - 1].content += chunk;
        this.cdr.detectChanges();
      },
      error: (err) => {
        this.chatMessages.pop();
        this.chatError = err?.detail || err?.error || 'Something went wrong. Is the backend running?';
        this.isChatLoading = false;
        this.cdr.detectChanges();
      },
      complete: () => {
        this.isChatLoading = false;
        this.cdr.detectChanges();
      },
    });
  }

  onChatKeydown(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.onSendQuestion();
    }
  }

  onResetChat(): void {
    this.chatMessages = [];
    this.chatQuestion = '';
    this.chatError = '';
  }

  onAskRag(): void {
    if (!this.ragQuestion.trim() || !this.filename || this.isRagLoading) return;

    const question = this.ragQuestion.trim();
    this.ragQuestion = '';
    this.ragError = '';

    // history = all completed turns before this question
    const history = [...this.ragMessages];
    this.ragMessages.push({ role: 'user', content: question });
    this.ragMessages.push({ role: 'assistant', content: '' });
    this.isRagLoading = true;

    this.summarizerService.askQuestion(this.filename, question, history).subscribe({
      next: (chunk: string) => {
        this.ragMessages[this.ragMessages.length - 1].content += chunk;
        this.cdr.detectChanges();
      },
      error: (err) => {
        this.ragMessages.pop();
        this.ragError = err?.detail || err?.error || 'Could not get an answer. Make sure the document was summarized first.';
        this.isRagLoading = false;
        this.cdr.detectChanges();
      },
      complete: () => {
        this.isRagLoading = false;
        this.cdr.detectChanges();
      },
    });
  }

  onRagKeydown(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.onAskRag();
    }
  }

  onResetRag(): void {
    this.ragMessages = [];
    this.ragQuestion = '';
    this.ragError = '';
  }

  copyToClipboard(): void {
    navigator.clipboard.writeText(this.summary);
  }
}
