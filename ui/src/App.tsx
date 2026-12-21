import React, { Suspense, lazy, useState } from 'react';
import { BrowserRouter as Router, createBrowserRouter, RouterProvider, Route, Routes, Navigate } from 'react-router-dom';
import { AuthProvider } from './contexts/AuthContext';
import { AppsProvider } from './contexts/AppsContext';
import { ThemeProvider } from './contexts/ThemeContext';
import { TooltipProvider } from './components/ui/tooltip';
import ProtectedRoute from './components/ProtectedRoute';
import AuthLayout from './layouts/AuthLayout';
import DashboardLayout from './layouts/DashboardLayout';
import ErrorBoundary from './components/ErrorBoundary';
import { Toaster } from './components/ui/sonner';
import './index.css'

// Lazy-loaded pages
const LandingPage = lazy(() => import('./pages/LandingPage'));
const Login = lazy(() => import('./pages/Login'));
const Register = lazy(() => import('./pages/Register'));
const VerifyOTP = lazy(() => import('./pages/VerifyOTP'));
const Welcome = lazy(() => import('./pages/Welcome'));
const ForgotPassword = lazy(() => import('./pages/ForgotPassword'));
const ResetPassword = lazy(() => import('./pages/ResetPassword'));
const SSOCallback = lazy(() => import('./pages/SSOCallback'));
const TermsOfService = lazy(() => import('./pages/TermsOfService'));
const PrivacyPolicy = lazy(() => import('./pages/PrivacyPolicy'));
const AcceptableUsePolicy = lazy(() => import('./pages/AcceptableUsePolicy'));
const DataDeletion = lazy(() => import('./pages/DataDeletion'));
const Pricing = lazy(() => import('./pages/Pricing'));
const AppsList = lazy(() => import('./pages/AppsList'));
const TenantsList = lazy(() => import('./pages/TenantsList'));
const TenantDetail = lazy(() => import('./pages/TenantDetail'));
const AppDetail = lazy(() => import('./pages/AppDetail'));
const Dashboard = lazy(() => import('./pages/Dashboard'));
const WorkspaceBilling = lazy(() => import('./pages/WorkspaceBilling'));
const WorkflowsList = lazy(() => import('./pages/workflows/WorkflowsList'));
const WorkflowBuilder = lazy(() => import('./pages/workflows/WorkflowBuilder'));
const WorkflowExecutions = lazy(() => import('./pages/workflows/WorkflowExecutions'));
const DigestRulesList = lazy(() => import('./pages/digest/DigestRulesList'));
const TopicsList = lazy(() => import('./pages/topics/TopicsList'));
const AuditLogsList = lazy(() => import('./pages/audit/AuditLogsList'));
const TemplateLibrary = lazy(() => import('./pages/TemplateLibrary'));
const DocsLayout = lazy(() => import('./pages/docs/DocsLayout'));
const DocsPage = lazy(() => import('./pages/docs/DocsPage'));
const ApiReferencePage = lazy(() => import('./pages/docs/ApiReferencePage'));
const BillingPortal = lazy(() => import('./pages/portal/BillingPortal'));

// Eager-loaded global components
import CommandPalette from './components/CommandPalette';
import { BillingRouteGuard } from './components/navigation/BillingRouteGuard';

// Loading fallback (shown while lazy chunk loads)
const PageLoader = () => (
  <div className="flex items-center justify-center h-screen">
    <div className="h-8 w-8 animate-spin rounded-full border-4 border-muted border-t-foreground" />
  </div>
);

const DashboardApp: React.FC = () => {
  return (
    <BillingRouteGuard>
      <ThemeProvider>
        <AuthProvider>
          <AppsProvider>
            <ErrorBoundary>
              <TooltipProvider>
                <Suspense fallback={<PageLoader />}>
                  <Routes>
                    {/* Landing page — standalone, no layout wrapper */}
                    <Route path="/" element={<LandingPage />} />
                    <Route path="/pricing" element={<Pricing />} />

                    {/* Auth routes — centered card layout */}
                    <Route element={<AuthLayout />}>
                      <Route path="/login" element={<Login />} />
                      <Route path="/register" element={<Register />} />
                      <Route path="/verify-otp" element={<VerifyOTP />} />
                      <Route path="/welcome" element={<Welcome />} />
                      <Route path="/forgot-password" element={<ForgotPassword />} />
                      <Route path="/reset-password" element={<ResetPassword />} />
                    </Route>

                    {/* SSO callback — no layout */}
                    <Route path="/auth/callback" element={<SSOCallback />} />

                    {/* Protected dashboard routes — sidebar layout */}
                    <Route element={<ProtectedRoute><DashboardLayout /></ProtectedRoute>}>
                      <Route path="/apps" element={<AppsList />} />
                      <Route path="/apps/:id" element={<AppDetail />} />
                      <Route path="/tenants" element={<TenantsList />} />
                      <Route path="/tenants/:id" element={<TenantDetail />} />
                      <Route path="/apps/:id/templates/library" element={<TemplateLibrary />} />
                      <Route path="/billing" element={<WorkspaceBilling />} />
                      <Route path="/dashboard" element={<Dashboard />} />
                      <Route path="/workflows" element={<WorkflowsList />} />
                      <Route path="/workflows/new" element={<WorkflowBuilder />} />
                      <Route path="/workflows/:id" element={<WorkflowBuilder />} />
                      <Route path="/workflows/executions" element={<WorkflowExecutions />} />
                      <Route path="/digest-rules" element={<DigestRulesList />} />
                      <Route path="/topics" element={<TopicsList />} />
                      <Route path="/audit" element={<AuditLogsList />} />
                    </Route>

                    {/* Documentation hub — public, no auth required */}
                    <Route element={<DashboardLayout />}>
                      <Route path="/docs" element={<DocsLayout />}>
                        <Route index element={<Navigate to="/docs/getting-started" replace />} />
                        <Route path="api" element={<ApiReferencePage />} />
                        <Route path=":slug" element={<DocsPage />} />
                      </Route>
                    </Route>

                    {/* Catch-all redirect */}
                    <Route path="/terms" element={<TermsOfService />} />
                    <Route path="/privacy" element={<PrivacyPolicy />} />
                    <Route path="/acceptable-use" element={<AcceptableUsePolicy />} />
                    <Route path="/data-deletion" element={<DataDeletion />} />
                    <Route path="*" element={<Navigate to="/" replace />} />
                  </Routes>
                </Suspense>
              </TooltipProvider>
            </ErrorBoundary>
            <CommandPalette />
            <Toaster />
          </AppsProvider>
        </AuthProvider>
      </ThemeProvider>
    </BillingRouteGuard>
  );
};

function DashboardRouter() {
  const [router] = useState(() => createBrowserRouter([{ path: '*', element: <DashboardApp /> }]));
  return <RouterProvider router={router} />;
}

const App: React.FC = () => {
  // Public bearer-link pages never mount dashboard session providers or analytics.
  if (window.location.pathname.startsWith('/portal/')) return <Router><ThemeProvider><Suspense fallback={<PageLoader/>}><BillingPortal/></Suspense></ThemeProvider></Router>;
  return <DashboardRouter />;
};

export default App;
